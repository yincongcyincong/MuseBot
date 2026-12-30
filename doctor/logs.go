package doctor

import (
	"bufio"
	"os"
	"regexp"
)

var telegramToken = regexp.MustCompile(`bot[0-9]{5,}:[A-Za-z0-9_-]{20,}`)

func hasTelegramToken(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	reader := bufio.NewReaderSize(file, 64<<10)
	leaks := 0
	found := false
	for {
		chunk, err := reader.ReadSlice('\n')
		found = found || telegramToken.Match(chunk)
		if err == bufio.ErrBufferFull {
			continue
		}
		if found {
			leaks++
		}
		found = false
		if err != nil {
			return leaks, nil
		}
	}
}
