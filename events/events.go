package events

import "time"

type Archive struct {
	Base
	Folders
	Files
}

type Base = string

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

type Analysis struct {
	Move []Move
	Copy []string
}

type Move struct {
	From string
	To   string
}

type FolderScanned struct {
	Base           string
	FilesScanned   int
	FoldersScanned int
}

type FilesMoved struct {
	Base string
}

type FilesCopied struct{}

type FolderIdsSet struct{}

type CopyCommand struct {
	Origin    *File
	CopyBases []string
}
