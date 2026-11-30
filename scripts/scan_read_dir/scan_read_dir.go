package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	paths := []string{os.Args[1]}

	for len(paths) > 0 {
		path := paths[0]
		paths = paths[1:]

		entries, err := os.ReadDir(path)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			fmt.Println(entry.Name())
			if entry.IsDir() {
				paths = append(paths, filepath.Join(path, entry.Name()))
			}
		}
	}
}
