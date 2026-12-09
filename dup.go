package main

import (
	"dup/ui"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"golang.org/x/text/unicode/norm"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: dup <origin> <copy>...")
		return
	}

	logName := os.Getenv("DUP_LOG")
	if logName != "" {
		logFile, err := os.Create(logName)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		defer logFile.Close()

		log.SetOutput(logFile)
		log.SetFlags(log.Lmicroseconds)
	} else {
		log.SetOutput(io.Discard)
	}

	bases := []string{}
	for _, path := range os.Args[1:] {
		err := os.MkdirAll(path, 0755)
		if err != nil {
			log.Printf("Failed to scan archives: %v\n", err)
			panic(err)
		}
		base, err := absPath(path)
		if err != nil {
			log.Printf("Failed to read base: %q: %v\n", path, err)
			panic(err)
		}
		bases = append(bases, base)
	}

	ui.Run(bases)
}

func absPath(path string) (string, error) {
	var err error
	path, err = filepath.Abs(path)
	path = norm.NFC.String(path)
	if err != nil {
		return "", err
	}

	_, err = os.Stat(path)
	if err != nil {
		return "", err
	}
	return path, nil
}
