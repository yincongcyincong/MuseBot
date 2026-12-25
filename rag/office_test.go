package rag

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/utils"
)

func zipFixture(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, content := range files {
		f, err := w.Create(name)
		require.NoError(t, err)
		_, err = f.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, w.Close())
	return buf.Bytes()
}

const docxBody = `<?xml version="1.0" encoding="UTF-8"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:r><w:t>季度</w:t></w:r><w:r><w:t xml:space="preserve"> 报告</w:t></w:r></w:p>
<w:p></w:p>
<w:p><w:r><w:t>第一行</w:t><w:br/><w:t>第二行</w:t><w:tab/><w:t>&amp; 结束</w:t></w:r></w:p>
<w:tbl><w:tr><w:tc><w:p><w:r><w:t>A1</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>B1</w:t></w:r></w:p></w:tc></w:tr></w:tbl>
</w:body></w:document>`

func docxFixture(t *testing.T) []byte {
	return zipFixture(t, map[string]string{"[Content_Types].xml": "<Types/>", "word/document.xml": docxBody})
}

func xlsxFixture(t *testing.T) []byte {
	return zipFixture(t, map[string]string{
		"[Content_Types].xml": "<Types/>",
		"xl/workbook.xml": `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheets><sheet name="销售" sheetId="1" r:id="rId1"/><sheet name="Notes" sheetId="2" r:id="rId2"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Target="/xl/worksheets/notes.xml"/></Relationships>`,
		"xl/sharedStrings.xml": `<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<si><t>产品</t></si><si><t>金额</t></si><si><r><t>苹</t></r><r><t>果</t></r></si></sst>`,
		"xl/worksheets/sheet1.xml": `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>
<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>
<row r="2"><c r="A2" t="s"><v>2</v></c><c r="B2"><v>12.5</v></c><c r="C2" t="b"><v>1</v></c></row>
<row r="3"></row>
</sheetData></worksheet>`,
		"xl/worksheets/notes.xml": `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>
<row r="1"><c r="A1" t="inlineStr"><is><t>备注	内容</t></is></c></row>
</sheetData></worksheet>`,
	})
}

func TestParseDocx(t *testing.T) {
	text, err := ParseDocument("report.docx", bytes.NewReader(docxFixture(t)))
	require.NoError(t, err)
	require.Equal(t, "季度 报告\n第一行\n第二行\t& 结束\nA1\tB1", text)
}

func TestParseXlsx(t *testing.T) {
	text, err := ParseDocument("sales.XLSX", bytes.NewReader(xlsxFixture(t)))
	require.NoError(t, err)
	require.Equal(t, "## 销售\n产品\t金额\n苹果\t12.5\tTRUE\n\n## Notes\n备注 内容", text)
}

func TestParseXlsxKeepsBlankCellsInPlace(t *testing.T) {
	sheet := `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>
<row r="1"><c r="A1" t="inlineStr"><is><t>Item</t></is></c><c r="B1" t="inlineStr"><is><t>Cost</t></is></c><c r="C1" t="inlineStr"><is><t>Owner</t></is></c></row>
<row r="2"><c r="A2" t="inlineStr"><is><t>Lamp</t></is></c><c r="C2" t="inlineStr"><is><t>Pat</t></is></c></row>
<row r="3"><c r="A3"/><c r="B3"><v>7</v></c><c r="C3"/></row>
<row r="4"><c r="C4" t="inlineStr"><is><t>Kim</t></is></c></row>
<row r="5"><c><v>1</v></c><c><v>2</v></c><c r="AB5"><v>28</v></c><c><v>29</v></c></row>
<row r="6"><c r="A6"><v>1</v></c><c r="ZZZZZZ6"><v>2</v></c></row>
</sheetData></worksheet>`
	text, err := ParseDocument("costs.xlsx", bytes.NewReader(zipFixture(t, map[string]string{
		"xl/workbook.xml":          `<workbook><sheets><sheet name="Costs"/></sheets></workbook>`,
		"xl/worksheets/sheet1.xml": sheet,
	})))
	require.NoError(t, err)
	require.Equal(t, strings.Join([]string{
		"## Costs",
		"Item\tCost\tOwner",
		"Lamp\t\tPat",
		"\t7",
		"\t\tKim",
		"1\t2" + strings.Repeat("\t", 26) + "28\t29",
		"1\t2",
	}, "\n"), text)
}

func TestParseMarkdown(t *testing.T) {
	for _, name := range []string{"notes.md", "notes.markdown"} {
		text, err := ParseDocument(name, strings.NewReader("# 标题\n\n- 项目"))
		require.NoError(t, err)
		require.Equal(t, "# 标题\n\n- 项目", text)
	}
}

func TestDetectOfficeDocuments(t *testing.T) {
	docx, xlsx := docxFixture(t), xlsxFixture(t)
	require.Equal(t, ".docx", utils.DetectDocumentType("", docx))
	require.Equal(t, ".xlsx", utils.DetectDocumentType("", xlsx))
	require.Equal(t, ".docx", utils.DetectDocumentType("a.DOCX", docx))
	require.Equal(t, ".md", utils.DetectDocumentType("readme.md", []byte("# hi")))
	require.Empty(t, utils.DetectDocumentType("fake.docx", xlsx), "extension must match the archive contents")
	require.Empty(t, utils.DetectDocumentType("", zipFixture(t, map[string]string{"a.txt": "x"})), "plain zip files are not documents")
	require.Empty(t, utils.DetectDocumentType("broken.xlsx", []byte("PK\x03\x04 not a zip")))
}

func TestOfficeDocumentErrors(t *testing.T) {
	_, err := ParseDocument("broken.docx", strings.NewReader("PK\x03\x04 not a zip"))
	require.ErrorContains(t, err, "open office document")

	_, err = ParseDocument("empty.docx", bytes.NewReader(zipFixture(t, map[string]string{"x": "y"})))
	require.ErrorContains(t, err, "word/document.xml")

	_, err = ParseDocument("bad.xlsx", bytes.NewReader(zipFixture(t, map[string]string{"xl/workbook.xml": "<workbook"})))
	require.ErrorContains(t, err, "parse xlsx workbook")

	huge := "<w:document><w:body><w:p><w:r><w:t>" + strings.Repeat("x", maxOfficeTextBytes+1) + "</w:t></w:r></w:p></w:body></w:document>"
	_, err = ParseDocument("huge.docx", bytes.NewReader(zipFixture(t, map[string]string{"word/document.xml": huge})))
	require.ErrorIs(t, err, errOfficeTooLarge)
}

func TestKnowledgeBaseLoadsOfficeFiles(t *testing.T) {
	dir, _ := setupKnowledgeBase(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "report.docx"), docxFixture(t), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sales.xlsx"), xlsxFixture(t), 0600))
	docs, err := handleKnowledgeBase(t.Context())
	require.NoError(t, err)
	require.Len(t, docs, 2)
	require.Equal(t, "report.docx", docs[0].Metadata["file_name"])
	require.Contains(t, docs[0].PageContent, "季度 报告")
	require.Equal(t, "sales.xlsx", docs[1].Metadata["file_name"])
	require.Contains(t, docs[1].PageContent, "苹果\t12.5")
}
