package types

type FolderScanned struct {
	Base           string
	FilesScanned   int
	FoldersScanned int
}

type ArchiveScanned struct {
	Base    string
	Archive *Folder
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
