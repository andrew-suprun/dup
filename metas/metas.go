package metas

import (
	"time"
)

type Analysis struct {
	Move []Move
	Copy []string
}

type Move struct {
	From string
	To   string
}

type Folder struct {
	Parent     *Folder
	Name       string
	Id         string
	Subfolders Folders
	Files      Files
}

type Folders map[string]*Folder

type File struct {
	Parent  *Folder
	Name    string
	Size    int64
	ModTime time.Time
	Hash    string
}

type Files map[string]*File

func (self *Folder) Clone() *Folder {
	clone := &Folder{
		Name:       self.Name,
		Id:         self.Id,
		Files:      map[string]*File{},
		Subfolders: map[string]*Folder{},
	}
	for _, file := range self.Files {
		clone.AddFile(file.Name, file.Size, file.ModTime, file.Hash)
	}
	for _, subfolder := range self.Subfolders {
		subfloderClone := subfolder.Clone()
		subfloderClone.Parent = clone
		clone.Subfolders[subfloderClone.Name] = subfloderClone
	}
	return clone
}

func (self *Folder) AddSubfolder(name string) *Folder {
	folder := &Folder{
		Parent:     self,
		Name:       name,
		Subfolders: Folders{},
		Files:      Files{},
	}
	if self != nil {
		self.Subfolders[name] = folder
	}
	return folder
}

func (self *Folder) AddFile(name string, size int64, modTime time.Time, hash string) *File {
	file := &File{
		Parent:  self,
		Name:    name,
		Size:    size,
		ModTime: modTime,
		Hash:    hash,
	}
	if self != nil {
		self.Files[name] = file
	}
	return file
}

func (self *Folder) GetSubfolder(name string) *Folder {

	if _, ok := self.Files[name]; ok {
		panic("Cannot GetSubfolder(). A file with the same name exists.")
	}
	if subfolder, ok := self.Subfolders[name]; ok {
		return subfolder
	}
	return self.AddSubfolder(name)
}

func (self *Folder) Path() []string {
	if self.Parent == nil {
		return []string{self.Name}
	}
	return append(self.Parent.Path(), self.Name)
}

func (self *Folder) Remove() {
	delete(self.Parent.Subfolders, self.Name)
}

func (self *Folder) Move(path []string) {
	self.Remove()
	parentFolder := self
	for parentFolder.Parent != nil {
		parentFolder = parentFolder.Parent
	}
	for _, name := range path[:len(path)-1] {
		parentFolder = parentFolder.GetSubfolder(name)
	}
	name := path[len(path)-1]
	if _, ok := parentFolder.Subfolders[name]; ok {
		panic("Cannot move Folder. A Folder with the same name exists.")
	}
	if _, ok := parentFolder.Files[name]; ok {
		panic("Cannot move Folder. A File with the same name exists.")
	}
	parentFolder.Subfolders[name] = self
	self.Name = name
	self.Parent = parentFolder
}

// func (folder *Folder) FindByPath(path []string) *Folder {
// 	if len(path) == 0 {
// 		return folder
// 	}
// 	name := path[0]
// 	for _, childFolder := range folder.Subfolders {
// 		if childFolder.Name == name {
// 			return childFolder.FindByPath(path[1:])
// 		}
// 	}
// 	return nil
// }

// func (folder *Folder) FindBy(f func(*Folder) bool) *Folder {
// 	if f(folder) {
// 		return folder
// 	}
// 	for _, childFolder := range folder.Subfolders {
// 		if f(childFolder) {
// 			return childFolder.FindBy(f)
// 		}
// 	}
// 	return nil
// }

func (self *Folder) FindByHash(hash string) *File {
	for _, file := range self.Files {
		if file.Hash == hash {
			return file
		}
	}
	for _, subfolder := range self.Subfolders {
		file := subfolder.FindByHash(hash)
		if file != nil {
			return file
		}
	}
	return nil
}

func (file *File) Path() []string {
	return append(file.Parent.Path(), file.Name)
}

func (file *File) Remove() {
	delete(file.Parent.Files, file.Name)
}

func (file *File) Move(path []string) {
	file.Remove()
	parentFolder := file.Parent
	for parentFolder.Parent != nil {
		parentFolder = parentFolder.Parent
	}
	for _, name := range path[:len(path)-1] {
		parentFolder = parentFolder.GetSubfolder(name)
	}
	name := path[len(path)-1]
	if _, ok := parentFolder.Subfolders[name]; ok {
		panic("Cannot move File. A Folder with the same name exists.")
	}
	if _, ok := parentFolder.Files[name]; ok {
		panic("Cannot move File. A File with the same name exists.")
	}
	parentFolder.Files[name] = file
	file.Name = name
	file.Parent = parentFolder
}
