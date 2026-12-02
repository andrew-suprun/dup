package types

import (
	"strings"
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

func (archive Archive) MoveFolder(oldPath, newPath string) {
	for idx := range archive.Folders {
		folder := &archive.Folders[idx]
		if strings.HasPrefix(folder.Path, oldPath) {
			strings.Replace(folder.Path, oldPath, newPath, 1)
		}
	}
	archive.MoveFile(oldPath, newPath)
}
func (archive Archive) MoveFile(oldPath, newPath string) {
	for idx := range archive.Files {
		file := &archive.Files[idx]
		if strings.HasPrefix(file.Path, oldPath) {
			strings.Replace(file.Path, oldPath, newPath, 1)
		}
	}
}
