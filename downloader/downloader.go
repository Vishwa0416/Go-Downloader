package downloader

import (
	"errors"
	"net/http"
	"strconv"
)

func getFileSize(url string) (int64, error) {
	resp, err := http.Head(url)
	if err != nil {
		return 0, err
	}

	size, err := strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 64)
	if err != nil || size == 0 {
		return 0, errors.New("cannot determine file size")
	}

	return size, nil
}

func Download(url, output string, workers int) error {
	size, err := getFileSize(url)
	if err != nil {
		return err
	}

	chunkSize := size / int64(workers)

	var ranges [][2]int64
	for i := 0; i < workers; i++ {
		start := int64(i) * chunkSize
		end := start + chunkSize - 1
		if i == workers-1 {
			end = size - 1
		}
		ranges = append(ranges, [2]int64{start, end})
	}

	return downloadChunks(url, output, ranges)
}
