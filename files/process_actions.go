package files

import (
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

func ProcessActions(actions Actions, link Link) {
	link.Started()
	defer link.Finished()
	defer link.Send(FilesProcessed{})

	for _, archiveActions := range actions.ArchivesMoves {
		processArchiveActions(archiveActions, actions.PurgeFilePath, actions.TempFilesPath, link)
	}
}

func processArchiveActions(actions struct {
	Base string
	FileActions
}, purgeFolder, tempFolder string, link Link) {
	for _, action := range actions.FileActions {
		if link.ShoudStop() {
			return
		}
		switch cmd := action.(type) {
		case Purge:
			path := string(cmd)
			from := filepath.Join(actions.Base, path)
			to := filepath.Join(actions.Base, purgeFolder, path)
			if err := move(from, to); err != nil {
				link.Send(Error{Base: actions.Base, Err: err})
				return
			}
			link.Send(FilePurged{Base: actions.Base, Path: path})
		case MoveToTemp:
			path := string(cmd)
			from := filepath.Join(actions.Base, path)
			to := filepath.Join(actions.Base, tempFolder, path)
			if err := move(from, to); err != nil {
				link.Send(Error{Base: actions.Base, Err: err})
				return
			}
		case MoveFromTemp:
			from := filepath.Join(actions.Base, tempFolder, cmd.From)
			to := filepath.Join(actions.Base, cmd.To)
			if err := move(from, to); err != nil {
				link.Send(Error{Base: actions.Base, Err: err})
				return
			}
		case Move:
			from := filepath.Join(actions.Base, cmd.From)
			to := filepath.Join(actions.Base, cmd.To)
			if err := move(from, to); err != nil {
				link.Send(Error{Base: actions.Base, Err: err})
				return
			}
		case Copy:
			if err := copy(actions.Base, cmd, link); err != nil {
				link.Send(Error{Base: actions.Base, Err: err})
				return
			}
		default:
			panic("UNKNOWN COMMAND")
		}
	}
}

func move(from, to string) error {
	log.Printf("MOVE from %q\n       to %q\n\n", from, to)
	if filepath.Dir(from) != filepath.Dir(to) {
		err := os.MkdirAll(filepath.Dir(to), 0755)
		if err != nil {
			return err
		}
	}
	err := os.Rename(from, to)
	if err != nil {
		return err
	}
	return nil
}

const bufSize int64 = 256 * 1024

func copy(base string, cmd Copy, link Link) error {
	writers := map[string]*Writer{}

	defer func() {
		for _, writer := range writers {
			close(writer.commands)
		}
	}()

	if link.ShoudStop() {
		return nil
	}
	originPath := filepath.Join(base, cmd.Origin.Path)
	log.Println("COPY", originPath)
	copyWriters := []*Writer{}
	copyBases := []string{}
	for _, copyBase := range cmd.CopyBases {
		copyBases = append(copyBases, copyBase)
		log.Println("  to", copyBase)
		writer, _ := writers[copyBase]
		if writer == nil {
			writer = &Writer{commands: make(chan any, 16)}
			writers[copyBase] = writer
			go writer.run(base, link)
		}
		copyWriters = append(copyWriters, writer)
	}
	sourceFile, err := os.Open(originPath)
	if err != nil {
		link.Send(Error{Err: err})
		return err
	}
	for idx, writer := range copyWriters {
		writer.commands <- CreateFile{Base: copyBases[idx], Path: cmd.Origin.Path}
		link.Send(CopyStarted{Base: base, Path: cmd.Origin.Path})
	}

	var n int
	copied := 0
	for !link.ShoudStop() {
		buf := make([]byte, bufSize)
		n, err = sourceFile.Read(buf)
		if err != nil {
			break
		}
		for _, writer := range copyWriters {
			writer.commands <- WriteBuffer(buf[:n])
			copied += n
			link.Send(CopyProgress{
				Base:   base,
				Path:   cmd.Origin.Path,
				Copied: copied,
			})
		}
	}

	sourceFile.Close()
	link.Send(CopyFinished{Base: base, Path: cmd.Origin.Path})

	if err == io.EOF {
		for _, writer := range copyWriters {
			writer.commands <- CloseFile{cmd.Origin.Size, cmd.Origin.ModTime, cmd.Origin.Hash}
		}
	} else {
		for _, writer := range copyWriters {
			writer.commands <- RemoveFile{}
		}
	}

	return nil
}

type Writer struct {
	commands   chan any
	base, path string
	file       *os.File
}

type CreateFile struct {
	Base, Path string
}

type WriteBuffer []byte
type CloseFile struct {
	size    int64
	modTime time.Time
	hash    string
}
type RemoveFile struct{}

func (writer Writer) run(base string, link Link) {
	var err error

	link.Started()
	defer func() {
		if writer.file != nil && (err != nil || link.ShoudStop()) {
			os.Remove(filepath.Join(writer.base, writer.path))
		}
		link.Finished()
	}()

	sent := 0
	for cmd := range writer.commands {
		switch cmd := cmd.(type) {
		case CreateFile:
			link.Send(cmd)
			sent = 0
			writer.base = base
			writer.path = cmd.Path
			fullPath := filepath.Join(writer.base, writer.path)
			dirPath := filepath.Dir(fullPath)
			err = os.MkdirAll(dirPath, 0755)
			if err != nil {
				link.Send(Error{Base: base, Err: err})
				return
			}

			writer.file, err = os.Create(fullPath)
			if err != nil {
				link.Send(Error{Base: base, Err: err})
			}

		case WriteBuffer:
			n, writeErr := writer.file.Write(cmd)
			if writeErr != nil {
				link.Send(Error{Base: writer.base, Err: err})
				return
			}
			if n < len(cmd) {
				link.Send(Error{Base: writer.base, Err: errors.New("short file")})
				return
			}
			sent += n

		case CloseFile:
			link.Send(cmd)
			fullPath := filepath.Join(writer.base, writer.path)
			writer.file.Close()
			err = os.Chtimes(fullPath, time.Now(), cmd.modTime)

			var info os.FileInfo
			info, err = os.Stat(fullPath)
			if err == nil && info.Size() != cmd.size {
				os.Remove(fullPath)
				err = errors.New("Short file")
				link.Send(Error{Base: writer.base, Err: err})
				return
			}
			setFileHash(fullPath, cmd.size, cmd.modTime, cmd.hash)
			writer.file = nil

		case RemoveFile:
			os.Remove(filepath.Join(writer.base, writer.path))
		}
	}
}
