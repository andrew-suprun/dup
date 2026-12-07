package files

import (
	"log"
	"os"
	"path/filepath"
)

func MoveFiles(base string, cmds Commands, link Link, tempFolder, purgeFolder string) {
	link.Started()
	defer link.Finished()
	defer link.Send(FilesMoved{Base: base})

mainLoop:
	for _, cmd := range cmds {
		if link.ShoudStop() {
			return
		}
		var from, to string
		switch cmd := cmd.(type) {
		case PurgeFile:
			from = filepath.Join(base, string(cmd))
			to = filepath.Join(base, purgeFolder, string(cmd))
		case MoveToTemp:
			from = filepath.Join(base, string(cmd))
			to = filepath.Join(base, tempFolder, string(cmd))
		case MoveFromTemp:
			from = filepath.Join(base, tempFolder, cmd.From)
			to = filepath.Join(base, cmd.To)
		case Move:
			from = filepath.Join(base, cmd.From)
			to = filepath.Join(base, cmd.To)
		case Copy:
			continue mainLoop
		default:
			panic("UNKNOWN COMMAND")
		}
		if err := move(from, to); err != nil {
			link.Send(Error{Base: base, Err: err})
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
