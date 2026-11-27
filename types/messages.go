package types

type FolderScanned struct {
	Idx            int
	FilesScanned   int
	FoldersScanned int
}

type ArchiveScanned struct {
	Idx     int
	Archive *Folder
}

type FilesMoved struct {
	Idx int
}

type CopyCommand struct {
	Origin    *File
	CopyBases []string
}
