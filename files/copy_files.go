package files

import (
	"dup/types"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func CopyFiles(copyCommands []types.CopyCommand, events chan<- any, quit <-chan struct{}) {
	writers := map[string]*Writer{}

	defer func() {
		for _, writer := range writers {
			close(writer.commands)
		}
		events <- types.FilesCopied{}
	}()

	for i := range copyCommands {
		cmd := &copyCommands[i]
		origin := cmd.Origin
		pathSegmets := origin.Path()
		originPath := filepath.Join(pathSegmets...)
		filePath := filepath.Join(pathSegmets[1:]...)
		fmt.Println("COPY", originPath)
		copyWriters := []*Writer{}
		copyPaths := []string{}
		for _, dest := range cmd.CopyBases {
			copyPath := filepath.Join(dest, filePath)
			copyPaths = append(copyPaths, copyPath)
			fmt.Println("  to", copyPath)
			writer, _ := writers[dest]
			if writer == nil {
				writer = &Writer{commands: make(chan any, 16)}
				writers[dest] = writer
				go writer.run(events, quit)
			}
			copyWriters = append(copyWriters, writer)
		}
		for idx, writer := range copyWriters {
			writer.commands <- CreateFile(copyPaths[idx])
		}
	}
}

type Writer struct {
	commands chan any
	fullPath string
	file     *os.File
}

type CreateFile string
type WriteBuffer []byte
type CloseFile struct {
	size    int64
	modTime time.Time
	hash    string
}

func (writer Writer) run(events chan<- any, quit <-chan struct{}) {
	var err error
	for {
		select {
		case cmd := <-writer.commands:
			switch cmd := cmd.(type) {
			case CreateFile:
				writer.fullPath = string(cmd)
				dirPath := filepath.Dir(writer.fullPath)
				os.MkdirAll(dirPath, 0755)
				writer.file, err = os.Create(writer.fullPath)
				if err != nil {
					events <- err
				}

			case WriteBuffer:
				n, writeErr := writer.file.Write(cmd)
				if writeErr != nil {
					events <- err
				}
				if n < len(cmd) {
					events <- err
				}

			case CloseFile:
				writer.file.Close()
				os.Chtimes(writer.fullPath, time.Now(), cmd.modTime)

				info, err := os.Stat(writer.fullPath)
				if err == nil && info.Size() != cmd.size {
					os.Remove(writer.fullPath)
					events <- errors.New("Short file")
				}
				setFileHash(writer.fullPath, cmd.size, cmd.modTime, cmd.hash)
				writer.file = nil
			}
		case <-quit:
			if writer.file != nil {
				os.Remove(writer.fullPath)
			}
			return
		}
	}
}
