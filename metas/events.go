package metas

type FolderScanned struct {
	Idx            int
	FilesScanned   int
	FoldersScanned int
}

type ArchiveScanned struct {
	Idx  int
	Base *Folder
}

type FilesMoved struct {
	Idx int
}
