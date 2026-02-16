package downloader

import (
	"fmt"
	"io"
	"os"
)

func mergeFiles(output string, parts int) error {
	out, err := os.Create(output)
	if err != nil {
		return err
	}
	defer out.Close()

	for i := 0; i < parts; i++ {
		part, err := os.Open(fmt.Sprintf("part-%d", i))
		if err != nil {
			return err
		}
		io.Copy(out, part)
		part.Close()
		os.Remove(fmt.Sprintf("part-%d", i))
	}
	return nil
}
