package files

import (
	"dup/types"
	"fmt"
	"os"
	"path/filepath"
)

func MoveFiles(base string, cmds *types.Analysis, events chan<- any, quit <-chan struct{}, tempFolder, purgeFolder string) {
mainLoop:
	for _, cmd := range *cmds {
		if shouldQuit(quit) {
			return
		}
		var from, to string
		switch cmd := cmd.(type) {
		case types.PurgeFile:
			from = filepath.Join(base, string(cmd))
			to = filepath.Join(base, purgeFolder, string(cmd))
		case types.MoveToTemp:
			from = filepath.Join(base, string(cmd))
			to = filepath.Join(base, tempFolder, string(cmd))
		case types.MoveFromTemp:
			from = filepath.Join(base, tempFolder, cmd.From)
			to = filepath.Join(base, cmd.To)
		case types.Move:
			from = filepath.Join(base, cmd.From)
			to = filepath.Join(base, cmd.To)
		case types.Copy:
			continue mainLoop
		default:
			panic("UNKNOWN COMMAND")
		}
		if err := move(from, to); err != nil {
			events <- err
		}

	}
	events <- types.FilesMoved{Base: base}
}

func move(from, to string) error {
	fmt.Printf("MOVE from %q\n       to %q\n\n", from, to)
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
