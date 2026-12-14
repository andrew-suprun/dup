package files

import (
	"dup/dump"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

func ProcessActions(actions *Actions, link Link) {
	link.Started()
	defer link.Finished()
	defer link.Send(FilesProcessed{})

	for _, archiveActions := range actions.ArchivesMoves {
		processArchiveActions(archiveActions, actions.PurgeFilePath, actions.TempFilesPath, link)
	}
	processCopyActions(actions.ArchiveCopies, link)
}

func processArchiveActions(actions ArchiveActions, purgeFolder, tempFolder string, link Link) {
	for _, action := range actions.FileActions {
		if link.ShoudStop() {
			return
		}
		switch cmd := action.(type) {
		case Purge:
			from := filepath.Join(actions.Base, cmd.Path)
			to := filepath.Join(actions.Base, purgeFolder, cmd.Path)
			if err := move(from, to); err != nil {
				link.Send(Error{Base: actions.Base, Err: err})
				return
			}
			link.Send(FilePurged{Base: actions.Base, Path: cmd.Path})
		case MoveToTemp:
			from := filepath.Join(actions.Base, cmd.Path)
			to := filepath.Join(actions.Base, tempFolder, cmd.Path)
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
		default:
			panic("UNKNOWN COMMAND")
		}
	}
}

func processCopyActions(actions ArchiveCopies, link Link) {
	for _, action := range actions.CopyActions {
		if err := copy(actions.Base, action, link); err != nil {
			link.Send(Error{Base: actions.Base, Err: err})
			return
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
			go writer.run(copyBase, link)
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
		link.Send(CopyProgress{Base: base, Path: cmd.Origin.Path})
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
			link.Send(CopyProgress{Base: base, Path: cmd.Origin.Path, Copied: copied})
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
	commands chan any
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
	var (
		err  error
		path string
		file *os.File
		sent int
	)

	link.Started()
	defer func() {
		if file != nil && (err != nil || link.ShoudStop()) {
			os.Remove(filepath.Join(base, path))
		}
		link.Finished()
	}()

	for cmd := range writer.commands {
		switch cmd := cmd.(type) {
		case CreateFile:
			log.Printf("%s: cmd (%T): %v", base, cmd, dump.Dump(cmd))
			sent = 0
			path = cmd.Path
			fullPath := filepath.Join(base, path)
			dirPath := filepath.Dir(fullPath)
			err = os.MkdirAll(dirPath, 0755)
			if err != nil {
				link.Send(Error{Base: base, Err: err})
				return
			}

			file, err = os.Create(fullPath)
			log.Printf("%s: created file %q; err=%v", base, fullPath, err)
			if err != nil {
				link.Send(Error{Base: base, Err: err})
				return
			}

		case WriteBuffer:
			n, writeErr := file.Write(cmd)
			if writeErr != nil {
				log.Printf("%s: written %d bytes; err=%v", base, n, writeErr)
			}
			if writeErr != nil {
				link.Send(Error{Base: base, Err: err})
				return
			}
			if n < len(cmd) {
				link.Send(Error{Base: base, Err: errors.New("short file")})
				return
			}
			sent += n

		case CloseFile:
			log.Printf("%s: cmd (%T): %v", base, cmd, dump.Dump(cmd))
			fullPath := filepath.Join(base, path)
			file.Close()
			log.Printf("%s: closed %q", base, fullPath)
			err = os.Chtimes(fullPath, time.Now(), cmd.modTime)

			var info os.FileInfo
			info, err = os.Stat(fullPath)
			if err == nil && info.Size() != cmd.size {
				os.Remove(fullPath)
				log.Printf("%s: removed %q; size=%d expected=%d", base, fullPath, info.Size(), cmd.size)
				err = errors.New("Short file")
				link.Send(Error{Base: base, Err: err})
				return
			}
			setFileHash(fullPath, cmd.size, cmd.modTime, cmd.hash)
			file = nil

		case RemoveFile:
			log.Printf("%s: cmd (%T): %v", base, cmd, dump.Dump(cmd))
			os.Remove(filepath.Join(base, path))
			log.Printf("%s: removed %q", base, path)
		}
	}
}
