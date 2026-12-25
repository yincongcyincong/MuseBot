package rag

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"

	"github.com/yincongcyincong/langchaingo/schema"
	"github.com/yincongcyincong/langchaingo/textsplitter"
)

const (
	maxOfficePartBytes  = 64 << 20
	maxOfficeTotalBytes = 128 << 20
	maxOfficeTextBytes  = 4 << 20
	maxXlsxColumns      = 16384
)

var errOfficeTooLarge = errors.New("office document expands beyond the size limit")

type officeLoader struct {
	r     io.ReaderAt
	size  int64
	parse func(*officeArchive) (string, error)
}

func (l officeLoader) Load(ctx context.Context) ([]schema.Document, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	archive, err := openOfficeArchive(l.r, l.size)
	if err != nil {
		return nil, err
	}
	text, err := l.parse(archive)
	if err != nil {
		return nil, err
	}
	return []schema.Document{{PageContent: text, Metadata: map[string]any{}}}, nil
}

func (l officeLoader) LoadAndSplit(ctx context.Context, splitter textsplitter.TextSplitter) ([]schema.Document, error) {
	docs, err := l.Load(ctx)
	if err != nil {
		return nil, err
	}
	return textsplitter.SplitDocuments(splitter, docs)
}

type officeArchive struct {
	files map[string]*zip.File
	read  int64
}

func openOfficeArchive(r io.ReaderAt, size int64) (*officeArchive, error) {
	reader, err := zip.NewReader(r, size)
	if err != nil {
		return nil, fmt.Errorf("open office document: %w", err)
	}
	files := make(map[string]*zip.File, len(reader.File))
	for _, f := range reader.File {
		files[f.Name] = f
	}
	return &officeArchive{files: files}, nil
}

func (a *officeArchive) open(name string) ([]byte, error) {
	f, ok := a.files[name]
	if !ok {
		return nil, fmt.Errorf("office document is missing %s", name)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, maxOfficePartBytes+1))
	if err != nil {
		return nil, err
	}
	a.read += int64(len(data))
	if len(data) > maxOfficePartBytes || a.read > maxOfficeTotalBytes {
		return nil, errOfficeTooLarge
	}
	return data, nil
}

type textBuilder struct {
	strings.Builder
}

func (b *textBuilder) add(s string) error {
	if b.Len()+len(s) > maxOfficeTextBytes {
		return errOfficeTooLarge
	}
	b.WriteString(s)
	return nil
}

func parseDocx(a *officeArchive) (string, error) {
	data, err := a.open("word/document.xml")
	if err != nil {
		return "", err
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var out, line textBuilder
	var cells []string
	inText, tableDepth := false, 0
	endLine := func() error {
		text := strings.TrimRight(line.String(), " \t")
		line.Reset()
		if tableDepth > 0 {
			if len(cells) > 0 && text != "" {
				cells[len(cells)-1] = strings.TrimSpace(cells[len(cells)-1] + " " + text)
			}
			return nil
		}
		if text == "" {
			return nil
		}
		return out.add(text + "\n")
	}
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("parse docx: %w", err)
		}
		switch t := token.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "t":
				inText = true
			case "tab":
				err = line.add("\t")
			case "br", "cr":
				err = line.add("\n")
			case "tbl":
				tableDepth++
			case "tr":
				cells = cells[:0]
			case "tc":
				cells = append(cells, "")
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inText = false
			case "p":
				err = endLine()
			case "tr":
				if row := strings.TrimRight(strings.Join(cells, "\t"), "\t"); row != "" {
					err = out.add(row + "\n")
				}
			case "tbl":
				tableDepth--
			}
		case xml.CharData:
			if inText {
				err = line.add(string(t))
			}
		}
		if err != nil {
			return "", err
		}
	}
	if err := endLine(); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}

type xlsxSheet struct {
	Name string
	Path string
}

func xlsxSheets(a *officeArchive) ([]xlsxSheet, error) {
	data, err := a.open("xl/workbook.xml")
	if err != nil {
		return nil, err
	}
	var workbook struct {
		Sheets []struct {
			Name string `xml:"name,attr"`
			RID  string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sheets>sheet"`
	}
	if err := xml.Unmarshal(data, &workbook); err != nil {
		return nil, fmt.Errorf("parse xlsx workbook: %w", err)
	}
	targets := map[string]string{}
	if rels, err := a.open("xl/_rels/workbook.xml.rels"); err == nil {
		var relationships struct {
			Items []struct {
				ID     string `xml:"Id,attr"`
				Target string `xml:"Target,attr"`
			} `xml:"Relationship"`
		}
		if err := xml.Unmarshal(rels, &relationships); err != nil {
			return nil, fmt.Errorf("parse xlsx relationships: %w", err)
		}
		for _, rel := range relationships.Items {
			target := rel.Target
			if strings.HasPrefix(target, "/") {
				target = strings.TrimPrefix(target, "/")
			} else {
				target = path.Join("xl", target)
			}
			targets[rel.ID] = target
		}
	}
	sheets := make([]xlsxSheet, 0, len(workbook.Sheets))
	for i, sheet := range workbook.Sheets {
		target := targets[sheet.RID]
		if target == "" {
			target = "xl/worksheets/sheet" + strconv.Itoa(i+1) + ".xml"
		}
		sheets = append(sheets, xlsxSheet{Name: sheet.Name, Path: target})
	}
	return sheets, nil
}

func xlsxSharedStrings(a *officeArchive) ([]string, error) {
	if _, ok := a.files["xl/sharedStrings.xml"]; !ok {
		return nil, nil
	}
	data, err := a.open("xl/sharedStrings.xml")
	if err != nil {
		return nil, err
	}
	var table struct {
		Items []struct {
			Text string   `xml:"t"`
			Runs []string `xml:"r>t"`
		} `xml:"si"`
	}
	if err := xml.Unmarshal(data, &table); err != nil {
		return nil, fmt.Errorf("parse xlsx shared strings: %w", err)
	}
	values := make([]string, len(table.Items))
	for i, item := range table.Items {
		values[i] = item.Text + strings.Join(item.Runs, "")
	}
	return values, nil
}

func xlsxColumn(ref string) int {
	column := 0
	for _, r := range ref {
		if r < 'A' || r > 'Z' {
			break
		}
		column = column*26 + int(r-'A') + 1
		if column > maxXlsxColumns {
			return 0
		}
	}
	return column
}

func parseXlsx(a *officeArchive) (string, error) {
	sheets, err := xlsxSheets(a)
	if err != nil {
		return "", err
	}
	shared, err := xlsxSharedStrings(a)
	if err != nil {
		return "", err
	}
	var out textBuilder
	for _, sheet := range sheets {
		data, err := a.open(sheet.Path)
		if err != nil {
			return "", err
		}
		var worksheet struct {
			Rows []struct {
				Cells []struct {
					Ref    string   `xml:"r,attr"`
					Type   string   `xml:"t,attr"`
					Value  string   `xml:"v"`
					Inline string   `xml:"is>t"`
					Runs   []string `xml:"is>r>t"`
				} `xml:"c"`
			} `xml:"sheetData>row"`
		}
		if err := xml.Unmarshal(data, &worksheet); err != nil {
			return "", fmt.Errorf("parse xlsx sheet %s: %w", sheet.Name, err)
		}
		if err := out.add("## " + sheet.Name + "\n"); err != nil {
			return "", err
		}
		for _, row := range worksheet.Rows {
			cells := make([]string, 0, len(row.Cells))
			for _, cell := range row.Cells {
				for column := xlsxColumn(cell.Ref); len(cells) < column-1; {
					cells = append(cells, "")
				}
				value := cell.Value
				switch cell.Type {
				case "s":
					if index, err := strconv.Atoi(value); err == nil && index >= 0 && index < len(shared) {
						value = shared[index]
					}
				case "inlineStr":
					value = cell.Inline + strings.Join(cell.Runs, "")
				case "b":
					value = map[string]string{"0": "FALSE", "1": "TRUE"}[value]
				}
				cells = append(cells, strings.ReplaceAll(value, "\t", " "))
			}
			line := strings.TrimRight(strings.Join(cells, "\t"), "\t")
			if line == "" {
				continue
			}
			if err := out.add(line + "\n"); err != nil {
				return "", err
			}
		}
		if err := out.add("\n"); err != nil {
			return "", err
		}
	}
	return strings.TrimSpace(out.String()), nil
}
