package main

import (
	"fmt"
	"io/fs"
	"os"

	"golang.org/x/text/unicode/norm"
)

func main() {
	dirfs := os.DirFS(os.Args[1])
	fs.WalkDir(dirfs, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			fmt.Println("folder", norm.NFC.String(path))
		} else {
			fmt.Println("  file", norm.NFC.String(path))
		}
		return nil
	})
}
