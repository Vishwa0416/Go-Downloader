package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
)

func downloadChunks(url, output string, ranges [][2]int64) error {
	var wg sync.WaitGroup
	wg.Add(len(ranges))

	for i, r := range ranges {
		go func(i int, start, end int64) {
			defer wg.Done()
			req, _ := http.NewRequest("GET", url, nil)
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return
			}
			defer resp.Body.Close()

			partFile, _ := os.Create(fmt.Sprintf("part-%d", i))
			io.Copy(partFile, resp.Body)
			partFile.Close()
		}(i, r[0], r[1])
	}

	wg.Wait()
	return mergeFiles(output, len(ranges))
}

func mergeFiles(output string, numParts int) error {
	outFile, err := os.Create(output)
	if err != nil {
		return err
	}
	defer outFile.Close()

	for i := 0; i < numParts; i++ {
		partFileName := fmt.Sprintf("part-%d", i)
		partFile, err := os.Open(partFileName)
		if err != nil {
			return err
		}

		_, err = io.Copy(outFile, partFile)
		partFile.Close()
		if err != nil {
			return err
		}
		os.Remove(partFileName)
	}

	return nil
}
