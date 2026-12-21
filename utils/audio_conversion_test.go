//go:build unix

package utils

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wdvxdr1123/go-silk"
)

func TestSilkRejectsIncompleteAudio(t *testing.T) {
	for _, input := range []string{
		"#!SILK_V3",
		"\x02#!SILK_V3",
		"\x02#!SILK_V3\x01",
		"\x02#!SILK_V3\x00\x00",
		"\x02#!SILK_V3\xff\xff",
		"\x02#!SILK_V3\x02\x00a",
	} {
		for name, convert := range map[string]func([]byte) ([]byte, error){"mp3": SilkToMp3, "wav": SilkToWav} {
			got, err := convert([]byte(input))
			if got != nil || !errors.Is(err, silk.ErrInvalid) {
				t.Errorf("%s(%q) = %q, %v, want nil, ErrInvalid", name, input, got, err)
			}
		}
	}
}

func TestAudioConversionPipes(t *testing.T) {
	dir := t.TempDir()
	// Echo the argv and binary stdin separately from diagnostics, without requiring codecs.
	const stub = `#!/bin/sh
printf '%s\n' "$@"
cat
printf 'codec diagnostic' >&2
exit "$MUSE_TEST_FFMPEG_STATUS"
`
	if err := os.WriteFile(filepath.Join(dir, "ffmpeg"), []byte(stub), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	data := []byte{0, 255, 10, 0}
	for _, tc := range []struct {
		name    string
		convert func() ([]byte, error)
		args    string
		stdin   []byte
		prefix  string
	}{
		{"silk-mp3", func() ([]byte, error) { return silkPCMToMP3(data) }, "-f s16le -ar 16000 -ac 1 -i pipe:0 -codec:a libmp3lame -b:a 192k -f mp3 pipe:1", data, "details: "},
		{"amr-ogg", func() ([]byte, error) { return AmrToOgg(data) }, "-f amr -i pipe:0 -ar 16000 -c:a libopus -f ogg pipe:1", data, "details: "},
		{"ogg-mp3", func() ([]byte, error) { return OGGToMP3(data) }, "-i pipe:0 -acodec libmp3lame -f mp3 pipe:1", data, ""},
		{"pcm-amr", func() ([]byte, error) { return PCMToAMR(data, 44100, 2) }, "-f s16le -ar 44100 -ac 2 -i pipe:0 -ar 8000 -ac 1 -ab 12.2k -f amr pipe:1", data, ""},
		{"pcm-opus", func() ([]byte, error) { return PCMToOpus(data, 44100, 2) }, "-f s16le -ar 44100 -ac 2 -i pipe:0 -acodec libopus -ac 1 -ar 16000 -f opus pipe:1", data, ""},
		{"pcm-ogg", func() ([]byte, error) { return PCMToOGG(data, 44100) }, "-f s16le -ar 44100 -ac 1 -i - -c:a libopus -f ogg -", data, ""},
		{"pcm-mp3", func() ([]byte, error) { return GetAudioData("mp3", data) }, "-f s16le -ar 24000 -ac 1 -i - -f mp3 -", data, ""},
		{"mp4-mp3", func() ([]byte, error) { return MP4ToMP3(data) }, "-i pipe:0 -vn -acodec libmp3lame -f mp3 pipe:1", data, ""},
		{"amr-mp3", func() ([]byte, error) { return AmrToMp3(data) }, "-f amr -i pipe:0 -ar 16000 -ac 2 -c:a libmp3lame -b:a 192k -f mp3 pipe:1", data, "details: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("MUSE_TEST_FFMPEG_STATUS", "0")
			got, err := tc.convert()
			want := append([]byte(strings.ReplaceAll(tc.args, " ", "\n")+"\n"), tc.stdin...)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("got %q, %v; want %q", got, err, want)
			}
			t.Setenv("MUSE_TEST_FFMPEG_STATUS", "9")
			got, err = tc.convert()
			if got != nil || err == nil || err.Error() != "ffmpeg error: exit status 9, "+tc.prefix+"codec diagnostic" {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}
