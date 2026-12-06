package types

import (
	"fmt"
	"strings"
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
	builder := &strings.Builder{}
	for _, command := range a {
		switch cmd := command.(type) {
		case PurgeFile:
			fmt.Fprintf(builder, "Purge File:     %q\n", cmd)
		case MoveToTemp:
			fmt.Fprintf(builder, "Move To Temp:   %q\n", cmd)
		case MoveFromTemp:
			fmt.Fprintf(builder, "Move From Temp: %q To %q\n", cmd.From, cmd.To)
		case Move:
			fmt.Fprintf(builder, "Move From:      %q To %q\n", cmd.From, cmd.To)
		case Copy:
			fmt.Fprintf(builder, "Copy:           %q\n", cmd.Origin.Path)
		default:
			panic("UNKNOWN COMMAND")
		}
	}
	return builder.String()
}
