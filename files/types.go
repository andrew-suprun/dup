package files

import (
	"fmt"
	"strings"
	"time"
)

type Link interface {
	Started()
	Finished()
	ShoudStop() bool
	Send(event any)
}

// Actions

type Actions struct {
	TempFilesPath string
	PurgeFilePath string
	ArchivesMoves []ArchiveActions
	ArchiveCopies ArchiveCopies
}

type ArchiveActions struct {
	Base string
	FileActions
}

type ArchiveCopies struct {
	Base string
	CopyActions
}

type FileActions []FileAction

type FileAction any

type Purge string

type MoveToTemp string

type MoveFromTemp struct {
	From, To string
}

type Move struct {
	From, To string
}

type Copy struct {
	Origin    *File
	CopyBases []string
}

type CopyActions []Copy

// Events

type Archive struct {
	Base string
	Folders
	Files
}

type Folder struct {
	Path string
	Id   string
}

type Folders []Folder

type File struct {
	Path    string
	Size    int64
	ModTime time.Time
	Hash    string
}

type Files []File

type FilesScanned struct {
	Base    string
	Scanned int
}

type FilePurged struct {
	Base, Path string
}

type FilesPurged struct {
	Base, Path string
}

type CopyStarted struct {
	Base, Path string
}

type CopyProgress struct {
	Base, Path string
	Copied     int
}

type CopyFinished struct {
	Base, Path string
}

type FileCopied struct {
	Base, Path string
}

type FilesProcessed struct{}

type FolderIdsSet struct{}

type CleanedUp struct {
	Base string
}

type Error struct {
	Base string
	Err  error
}

// Analysis

type Analysis []FileCommand

type FileCommand any

func (archive Archive) GetFolder(path string) *Folder {
	for i := range archive.Folders {
		folder := &archive.Folders[i]
		if folder.Path == path {
			return folder
		}
	}
	return nil
}

func (archive Archive) FindById(id string) *Folder {
	for i := range archive.Folders {
		folder := &archive.Folders[i]
		if folder.Id == id {
			return folder
		}
	}
	return nil
}

func (archive Archive) GetFile(path string) *File {
	for i := range archive.Files {
		file := &archive.Files[i]
		if file.Path == path {
			return file
		}
	}
	return nil
}

func (a Analysis) String() string {
	builder := &strings.Builder{}
	for _, command := range a {
		switch cmd := command.(type) {
		case Purge:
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
