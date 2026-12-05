package types

import (
	"time"
)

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

type FilesMoved struct {
	Base string
}

type FilesCopied struct{}

type FolderIdsSet struct{}

type CleanedUp struct {
	Base string
}

type CopyCommand struct {
	Origin    *File
	CopyBases []string
}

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
