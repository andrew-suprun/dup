package files

import (
	"dup/types"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const bufSize int64 = 256 * 1024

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
		if shouldQuit(quit) {
			return
		}
		for idx, writer := range copyWriters {
			writer.commands <- CreateFile(copyPaths[idx])
		}
		sourceFile, err := os.Open(originPath)
		if err != nil {
			events <- err
		}

		var n int
		for err != io.EOF && !shouldQuit(quit) {
			if shouldQuit(quit) {
				break
			}
			buf := make([]byte, bufSize)
			n, err = sourceFile.Read(buf)
			if err == io.EOF {
				err = nil
				break
			} else if err != nil {
				events <- err
				break
			}
			for _, writer := range copyWriters {
				if shouldQuit(quit) {
					break
				}
				writer.commands <- WriteBuffer(buf[:n])
			}
		}

		sourceFile.Close()
		if err == nil {
			for _, writer := range copyWriters {
				writer.commands <- CloseFile{cmd.Origin.Size, cmd.Origin.ModTime, cmd.Origin.Hash}
			}
		} else {
			fmt.Println("err", err)
			for _, writer := range copyWriters {
				writer.commands <- RemoveFile{}
			}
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
type RemoveFile struct{}

func (writer Writer) run(events chan<- any, quit <-chan struct{}) {
	var err error
	for {
		select {
		case cmd := <-writer.commands:
			switch cmd := cmd.(type) {
			case CreateFile:
				writer.fullPath = string(cmd)
				dirPath := filepath.Dir(writer.fullPath)
				err = os.MkdirAll(dirPath, 0755)
				if err != nil {
					events <- err
					return
				}

				writer.file, err = os.Create(writer.fullPath)
				if err != nil {
					events <- err
				}
				fmt.Printf("created: %q\n", writer.fullPath)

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

			case RemoveFile:
				os.Remove(writer.fullPath)
				fmt.Printf("removed: %q\n", writer.fullPath)
			}

		case <-quit:
			if writer.file != nil {
				os.Remove(writer.fullPath)
			}
			return
		}
	}
}

func shouldQuit(quit <-chan struct{}) bool {
	select {
	case <-quit:
		return true
	default:
		return false
	}
}
