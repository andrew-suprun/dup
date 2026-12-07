package files

import (
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

const bufSize int64 = 256 * 1024

func CopyFiles(originBase string, copyCommands []Copy, link Link) {
	link.Started()

	writers := map[string]*Writer{}

	defer func() {
		for _, writer := range writers {
			close(writer.commands)
		}
		link.Send(FilesCopied{})
		link.Finished()
	}()

	for i := range copyCommands {
		if link.ShoudStop() {
			return
		}
		cmd := &copyCommands[i]
		originPath := filepath.Join(originBase, cmd.Origin.Path)
		log.Println("COPY", originPath)
		copyWriters := []*Writer{}
		copyPaths := []string{}
		for _, copyBase := range cmd.CopyBases {
			copyPath := filepath.Join(copyBase, cmd.Origin.Path)
			copyPaths = append(copyPaths, copyPath)
			log.Println("  to", copyPath)
			writer, _ := writers[copyBase]
			if writer == nil {
				writer = &Writer{commands: make(chan any, 16)}
				writers[copyBase] = writer
				go writer.run(copyBase, link)
			}
			copyWriters = append(copyWriters, writer)
		}
		for idx, writer := range copyWriters {
			writer.commands <- CreateFile(copyPaths[idx])
		}
		sourceFile, err := os.Open(originPath)
		if err != nil {
			link.Send(Error{Err: err})
			return
		}

		var n int
		for !link.ShoudStop() {
			buf := make([]byte, bufSize)
			n, err = sourceFile.Read(buf)
			if err != nil {
				break
			}
			for _, writer := range copyWriters {
				writer.commands <- WriteBuffer(buf[:n])
			}
		}

		sourceFile.Close()

		if err == io.EOF {
			for _, writer := range copyWriters {
				writer.commands <- CloseFile{cmd.Origin.Size, cmd.Origin.ModTime, cmd.Origin.Hash}
			}
		} else {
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

func (writer Writer) run(base string, link Link) {
	link.Started()
	defer link.Finished()

	var err error

	defer func() {
		if writer.file != nil && (err != nil || link.ShoudStop()) {
			os.Remove(writer.fullPath)
		}
	}()

	for {
		select {
		case cmd, ok := <-writer.commands:
			if !ok {
				return
			}
			switch cmd := cmd.(type) {
			case CreateFile:
				writer.fullPath = string(cmd)
				dirPath := filepath.Dir(writer.fullPath)
				err = os.MkdirAll(dirPath, 0755)
				if err != nil {
					link.Send(Error{Base: base, Err: err})
					return
				}

				writer.file, err = os.Create(writer.fullPath)
				if err != nil {
					link.Send(Error{Base: base, Err: err})
				}

			case WriteBuffer:
				n, writeErr := writer.file.Write(cmd)
				if writeErr != nil {
					link.Send(Error{Base: base, Err: err})
					return
				}
				if n < len(cmd) {
					link.Send(Error{Base: base, Err: err})
					return
				}

			case CloseFile:
				writer.file.Close()
				err = os.Chtimes(writer.fullPath, time.Now(), cmd.modTime)

				var info os.FileInfo
				info, err = os.Stat(writer.fullPath)
				if err == nil && info.Size() != cmd.size {
					os.Remove(writer.fullPath)
					err = errors.New("Short file")
					link.Send(Error{Base: base, Err: err})
					return
				}
				setFileHash(writer.fullPath, cmd.size, cmd.modTime, cmd.hash)
				writer.file = nil

			case RemoveFile:
				os.Remove(writer.fullPath)
			}
		}
	}
}
