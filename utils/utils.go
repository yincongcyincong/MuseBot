package utils

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/logger"
)

func Utf16len(s string) int {
	utf16Str := utf16.Encode([]rune(s))
	return len(utf16Str)
}

func TruncateUTF8(content string, maxBytes int) string {
	if maxBytes <= 0 || len(content) <= maxBytes {
		return content
	}
	cut := content[:maxBytes]
	for len(cut) > 0 {
		r, size := utf8.DecodeLastRuneInString(cut)
		if r != utf8.RuneError || size != 1 {
			break
		}
		cut = cut[:len(cut)-1]
	}
	return cut
}

func TruncateUTF8Tail(content string, maxBytes int) string {
	if maxBytes <= 0 || len(content) <= maxBytes {
		return content
	}
	cut := content[len(content)-maxBytes:]
	for len(cut) > 0 {
		r, size := utf8.DecodeRuneInString(cut)
		if r != utf8.RuneError || size != 1 {
			break
		}
		cut = cut[size:]
	}
	return cut
}

func ParseInt(str string) int {
	num, _ := strconv.Atoi(str)
	return num
}

func ReplaceCommand(content string, command string, botName string) string {
	mention := "@" + botName

	content = strings.ReplaceAll(content, command, mention)
	content = strings.ReplaceAll(content, mention, "")
	prompt := strings.TrimSpace(content)

	return prompt
}

func MD5(input string) string {
	hash := md5.Sum([]byte(input))

	md5Str := hex.EncodeToString(hash[:])
	return md5Str
}

func GetRobotProxyClient() *http.Client {
	transport := &http.Transport{}

	if conf.BaseConfInfo.RobotProxy != "" {
		proxy, err := url.Parse(conf.BaseConfInfo.RobotProxy)
		if err != nil {
			logger.Warn("parse proxy url fail", "err", err)
		}
		transport.Proxy = http.ProxyURL(proxy)
	}

	return &http.Client{
		Transport: transport,
		Timeout:   90 * time.Second,
	}
}

func GetLLMProxyClient() *http.Client {
	transport := &http.Transport{}

	if conf.BaseConfInfo.LLMProxy != "" {
		proxy, err := url.Parse(conf.BaseConfInfo.LLMProxy)
		if err != nil {
			logger.Warn("parse proxy url fail", "err", err)
		}
		transport.Proxy = http.ProxyURL(proxy)
	}

	return &http.Client{
		Transport: transport,
		Timeout:   5 * time.Minute,
	}
}

func FileRecognize(ctx context.Context, audioContent []byte) (string, error) {

	client := BuildAsrClient()
	client.Appid = conf.AudioConfInfo.VolAudioAppID
	client.Token = conf.AudioConfInfo.VolAudioToken
	client.Cluster = conf.AudioConfInfo.VolAudioRecCluster

	asrResponse, err := client.RequestAsr(audioContent)
	if err != nil {
		logger.ErrorCtx(ctx, "fail to request asr ", "err", err)
		return "", err
	}

	if len(asrResponse.Results) == 0 {
		logger.ErrorCtx(ctx, "fail to request asr", "results", asrResponse.Results)
		return "", errors.New("fail to request asr")
	}

	return asrResponse.Results[0].Text, nil

}

func FileToMd5(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := md5.New()

	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	md5sum := fmt.Sprintf("%x", hash.Sum(nil))
	return md5sum, nil
}

func SetStructFieldByJSONTag(s interface{}, key string, value interface{}) error {
	val := reflect.ValueOf(s)
	if val.Kind() != reflect.Ptr || val.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("want a struct，get a %T", s)
	}

	elem := val.Elem()
	typ := elem.Type()

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		fieldValue := elem.Field(i)

		jsonTag := field.Tag.Get("json")

		if jsonTag == key {
			if !fieldValue.CanSet() {
				return fmt.Errorf("field %s can't be set", field.Name)
			}

			if value == nil {
				return fmt.Errorf("field %s cannot be null", field.Name)
			}
			fieldType := fieldValue.Type()
			if fieldType.Kind() == reflect.Ptr {
				fieldType = fieldType.Elem()
			}
			data, err := json.Marshal(value)
			if err != nil {
				return err
			}
			if text, ok := value.(string); ok {
				switch fieldType.Kind() {
				case reflect.Bool:
					parsed, err := strconv.ParseBool(strings.TrimSpace(text))
					if err != nil {
						return fmt.Errorf("invalid boolean for %s: %w", field.Name, err)
					}
					data = []byte(strconv.FormatBool(parsed))
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					parsed, err := strconv.ParseInt(strings.TrimSpace(text), 10, fieldType.Bits())
					if err != nil {
						return fmt.Errorf("invalid integer for %s: %w", field.Name, err)
					}
					data = []byte(strconv.FormatInt(parsed, 10))
				case reflect.Float32, reflect.Float64:
					data = []byte(strings.TrimSpace(text))
				}
			}
			converted := reflect.New(fieldValue.Type())
			if err := json.Unmarshal(data, converted.Interface()); err != nil {
				return fmt.Errorf("invalid value for %s: %w", field.Name, err)
			}
			fieldValue.Set(converted.Elem())
			return nil
		}
	}

	return fmt.Errorf("can't find with key '%s' matched JSON field", key)
}

func ValueToString(value interface{}) string {
	if value == nil {
		return "nil"
	}

	v := reflect.ValueOf(value)
	t := reflect.TypeOf(value)

	if t.Kind() == reflect.Ptr {
		if v.IsNil() {
			return "nil"
		}
		v = v.Elem()
		t = v.Type()
	}

	switch t.Kind() {
	case reflect.String:
		return v.String()

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(v.Uint(), 10)

	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64)

	case reflect.Bool:
		return strconv.FormatBool(v.Bool())

	case reflect.Array, reflect.Slice:
		elements := make([]string, v.Len())
		for i := 0; i < v.Len(); i++ {
			elements[i] = ValueToString(v.Index(i).Interface())
		}
		return strings.Join(elements, ",")

	case reflect.Map:
		keys := v.MapKeys()
		parts := make([]string, len(keys))
		for i, key := range keys {
			val := v.MapIndex(key)
			parts[i] = fmt.Sprintf("%s: %s", ValueToString(key.Interface()), ValueToString(val.Interface()))
		}
		return fmt.Sprintf("{%s}", strings.Join(parts, ", "))

	case reflect.Struct:
		parts := make([]string, v.NumField())
		for i := 0; i < v.NumField(); i++ {
			field := v.Field(i)
			fieldName := t.Field(i).Name
			parts[i] = fmt.Sprintf("%s: %s", fieldName, ValueToString(field.Interface()))
		}
		return fmt.Sprintf("{%s}", strings.Join(parts, ", "))

	case reflect.Invalid:
		return "<invalid value>"

	default:
		return fmt.Sprintf("%v", value)
	}
}

func MapKeysToString(input interface{}) string {
	val := reflect.ValueOf(input)

	if val.Kind() != reflect.Map {
		return ""
	}

	keys := val.MapKeys()
	keyStrs := make([]string, len(keys))

	for i, key := range keys {
		keyStrs[i] = fmt.Sprint(key.Interface())
	}

	return strings.Join(keyStrs, ",")
}

func DetectAudioFormat(data []byte) string {
	if len(data) < 12 {
		return "unknown"
	}

	switch {
	case bytes.HasPrefix(data, []byte("OggS")):
		return "ogg"
	case bytes.HasPrefix(data, []byte("ID3")) || (data[0] == 0xFF && (data[1]&0xE0) == 0xE0):
		return "mp3"
	case bytes.HasPrefix(data, []byte("RIFF")) && string(data[8:12]) == "WAVE":
		return "wav"
	case bytes.HasPrefix(data, []byte("fLaC")):
		return "flac"
	case bytes.HasPrefix(data[4:], []byte("ftyp")):
		return "mp4"
	case len(data) >= 4 && data[0] == 0x1A && data[1] == 0x45 && data[2] == 0xDF && data[3] == 0xA3:
		return "webm"
	case bytes.HasPrefix(data, []byte("#!AMR")):
		return "amr"
	case bytes.HasPrefix(data, []byte("#!AMR-WB")):
		return "amr-wb"
	default:
		return "unknown"
	}
}

func DetectImageFormat(data []byte) string {
	if len(data) < 12 {
		return "unknown"
	}

	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return "jpeg"
	case bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}):
		return "png"
	case bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a")):
		return "gif"
	case bytes.HasPrefix(data, []byte{0x42, 0x4D}):
		return "bmp"
	case bytes.HasPrefix(data, []byte("RIFF")) && bytes.HasPrefix(data[8:], []byte("WEBP")):
		return "webp"
	default:
		return "unknown"
	}
}

func ConvertToPNGFile(imageContent []byte) (*os.File, error) {
	contentType := DetectImageFormat(imageContent)
	var img image.Image
	var err error

	if contentType == "png" {
		tmpFile, err := os.CreateTemp("", "image_*.png")
		if err != nil {
			return nil, fmt.Errorf("create tmp file fail: %v", err)
		}
		if _, err := tmpFile.Write(imageContent); err != nil {
			tmpFile.Close()
			return nil, fmt.Errorf("write tmp file fail: %v", err)
		}
		tmpFile.Seek(0, io.SeekStart)
		return tmpFile, nil
	}

	img, _, err = image.Decode(bytes.NewReader(imageContent))
	if err != nil {
		return nil, fmt.Errorf("image decode fail: %v", err)
	}

	tmpFile, err := os.CreateTemp("", "image_*.png")
	if err != nil {
		return nil, fmt.Errorf("create tmp file fail: %v", err)
	}

	if err := png.Encode(tmpFile, img); err != nil {
		tmpFile.Close()
		return nil, fmt.Errorf("png encode fail: %v", err)
	}

	tmpFile.Seek(0, io.SeekStart)
	return tmpFile, nil
}

func DetectVideoMimeType(data []byte) string {
	if len(data) < 12 {
		return "unknown"
	}

	if string(data[4:8]) == "ftyp" {
		return "mp4"
	}

	if data[0] == 0x1A && data[1] == 0x45 && data[2] == 0xDF && data[3] == 0xA3 {
		return "webm"
	}

	if string(data[:4]) == "OggS" {
		return "ogg"
	}

	return "unknown"
}

func DetectDocumentType(fileName string, data []byte) string {
	switch ext := strings.ToLower(filepath.Ext(fileName)); ext {
	case ".txt", ".pdf", ".csv", ".html", ".htm", ".md", ".markdown":
		return ext
	case ".docx", ".xlsx":
		if officeDocumentType(data) == ext {
			return ext
		}
		return ""
	}

	trimmed := strings.TrimSpace(string(data[:min(len(data), 512)]))
	switch {
	case bytes.HasPrefix(data, []byte("%PDF-")):
		return ".pdf"
	case bytes.HasPrefix(data, []byte("PK\x03\x04")):
		return officeDocumentType(data)
	case strings.HasPrefix(strings.ToLower(trimmed), "<!doctype html"),
		strings.HasPrefix(strings.ToLower(trimmed), "<html"):
		return ".html"
	case len(data) > 0 && LooksLikeText(data):
		return ".txt"
	default:
		return ""
	}
}

func officeDocumentType(data []byte) string {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return ""
	}
	for _, f := range reader.File {
		switch f.Name {
		case "word/document.xml":
			return ".docx"
		case "xl/workbook.xml":
			return ".xlsx"
		}
	}
	return ""
}

func LooksLikeText(data []byte) bool {
	sample := data[:min(len(data), 8192)]
	if len(sample) == 0 {
		return true
	}

	control := 0
	for _, b := range sample {
		if b < 32 && b != '\t' && b != '\n' && b != '\r' {
			control++
		}
	}
	return control*10 < len(sample)
}

func RandomFilename(ext string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)

	return fmt.Sprintf("%d_%s.%s", time.Now().UnixNano(), hex.EncodeToString(b), ext)
}

func NormalizeHTTP(addr string) string {
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	if !strings.HasPrefix(addr, "http://") {
		addr = "http://" + addr
	}
	return addr
}
