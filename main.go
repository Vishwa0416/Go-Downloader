
package main

import (
	"fmt"
	"go-downloader/downloader"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <URL>")
		return
	}

	url := os.Args[1]
	output := "output.file"

	err := downloader.Download(url, output, 4)
	if err != nil {
		fmt.Println("Download filed:", err)
		return
	}

	fmt.Println("Download completed!")
}