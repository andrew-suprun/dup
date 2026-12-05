package types

import (
	"bytes"
	"fmt"
)

type Analysis []FileCommand

type FileCommand any

type PurgeFile string

type MoveToTemp string

type MoveFromTemp struct {
	From, To string
}

type Move struct {
	From, To string
}

type Copy struct {
	Origin *File
}

func (a Analysis) String() string {
	buf := &bytes.Buffer{}
	for _, command := range a {
		switch cmd := command.(type) {
		case PurgeFile:
			fmt.Fprintf(buf, "Purge File:     %q\n", cmd)
		case MoveToTemp:
			fmt.Fprintf(buf, "Move To Temp:   %q\n", cmd)
		case MoveFromTemp:
			fmt.Fprintf(buf, "Move From Temp: %q To %q\n", cmd.From, cmd.To)
		case Move:
			fmt.Fprintf(buf, "Move From:      %q To %q\n", cmd.From, cmd.To)
		case Copy:
			fmt.Fprintf(buf, "Copy:           %q\n", cmd.Origin.Path)
		default:
			panic("UNKNOWN COMMAND")
		}
	}
	return buf.String()
}
