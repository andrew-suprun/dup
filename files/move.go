package files

import (
	"log"
	"os"
	"path/filepath"
	"time"
)

func MoveFiles(base string, cmds Analysis, link Link, tempFolder, purgeFolder string) {
	link.Started()
	defer link.Finished()
	defer link.Send(FilesMoved{Base: base})

mainLoop:
	for _, cmd := range cmds {
		time.Sleep(100 * time.Millisecond) // TODO remove
		if link.ShoudStop() {
			return
		}
		var from, to string
		var msg any
		switch cmd := cmd.(type) {
		case PurgeFile:
			from = filepath.Join(base, string(cmd))
			to = filepath.Join(base, purgeFolder, string(cmd))
			msg = FilePurged{Base: base}
		case MoveToTemp:
			from = filepath.Join(base, string(cmd))
			to = filepath.Join(base, tempFolder, string(cmd))
		case MoveFromTemp:
			from = filepath.Join(base, tempFolder, cmd.From)
			to = filepath.Join(base, cmd.To)
			msg = FileMoved{Base: base}
		case Move:
			from = filepath.Join(base, cmd.From)
			to = filepath.Join(base, cmd.To)
			msg = FileMoved{Base: base}
		case Copy:
			continue mainLoop
		default:
			panic("UNKNOWN COMMAND")
		}
		if err := move(from, to); err != nil {
			link.Send(Error{Base: base, Err: err})
			return
		}
		link.Send(msg)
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
