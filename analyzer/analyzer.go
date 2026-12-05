package analyzer

import (
	"bytes"
	"dup/types"
	"fmt"
	"strings"
)

type Analyzer struct {
	originArchive *types.Archive
	copyArchive   *types.Archive
	analysis      *types.Analysis
	tempFolders   map[*types.Folder]struct{}
	tempFiles     map[*types.File]struct{}
	analyzed      map[*types.File]struct{}
}

func Analyze(originArchive *types.Archive, copyArchive *types.Archive) *types.Analysis {
	a := &Analyzer{
		originArchive: originArchive,
		copyArchive:   copyArchive,
		analysis:      &types.Analysis{},
		tempFolders:   map[*types.Folder]struct{}{},
		tempFiles:     map[*types.File]struct{}{},
		analyzed:      map[*types.File]struct{}{},
	}

	fmt.Print(a.toString(originArchive))
	for idx := range a.originArchive.Folders {
		originFolder := a.originArchive.Folders[idx]
		if originFolder.Id == "" {
			continue
		}

		copyFolderById := a.copyArchive.FindById(originFolder.Id)
		if copyFolderById != nil && copyFolderById.Path != originFolder.Path {
			copyFolderByPath := a.copyArchive.GetFolder(originFolder.Path)
			if copyFolderByPath != nil && !a.isTempFolder(copyFolderByPath) {
				*a.analysis = append(*a.analysis, types.MoveToTemp(copyFolderByPath.Path))
				a.markFolderAsTemp(copyFolderByPath.Path)
			}
			if a.isTempFolder(copyFolderById) {
				*a.analysis = append(*a.analysis, types.MoveFromTemp{From: copyFolderById.Path, To: originFolder.Path})
				a.moveTempFolder(copyFolderById.Path, originFolder.Path)
			} else {
				*a.analysis = append(*a.analysis, types.Move{From: copyFolderById.Path, To: originFolder.Path})
				a.moveFolder(copyFolderById.Path, originFolder.Path)
			}
		}
	}

	for originIdx := range a.originArchive.Files {
		originFile := &a.originArchive.Files[originIdx]
		fmt.Println("origin", originFile.Path, originFile.Hash)

		var selectedCopyFile *types.File
		for copyIdx := range a.copyArchive.Files {
			copyFile := &a.copyArchive.Files[copyIdx]
			fmt.Println("copy", copyFile.Path, copyFile.Hash, a.isAnalyzed(copyFile))
			if copyFile.Hash == originFile.Hash && !a.isAnalyzed(copyFile) {
				if copyFile.Path == originFile.Path {
					selectedCopyFile = copyFile
					fmt.Println("selected.1", selectedCopyFile.Path, selectedCopyFile.Hash)
					break
				} else if selectedCopyFile == nil {
					selectedCopyFile = copyFile
					fmt.Println("selected.2", selectedCopyFile.Path, selectedCopyFile.Hash)
				}
			}
		}
		if selectedCopyFile != nil {
			fmt.Println("selected", selectedCopyFile.Path, selectedCopyFile.Hash)
			a.setAnalyzed(originFile)
			a.setAnalyzed(selectedCopyFile)
			if selectedCopyFile.Path != originFile.Path {
				*a.analysis = append(*a.analysis, types.Move{From: selectedCopyFile.Path, To: originFile.Path})
				selectedCopyFile.Path = originFile.Path
			}
		}
	}

	for copyIdx := range a.copyArchive.Files {
		copyFile := &a.copyArchive.Files[copyIdx]
		if !a.isAnalyzed(copyFile) {
			*a.analysis = append(*a.analysis, types.PurgeFile(copyFile.Path))
			a.setAnalyzed(copyFile)
		}
	}

	for originIdx := range a.originArchive.Files {
		originFile := &a.originArchive.Files[originIdx]
		if !a.isAnalyzed(originFile) {
			*a.analysis = append(*a.analysis, types.Copy(originFile.Path))
			a.setAnalyzed(originFile)
		}
	}

	return a.analysis
}

func (a Analyzer) moveFolder(oldPath, newPath string) {
	// fmt.Println("# rename from", oldPath, "to", newPath)
	for idx := range a.copyArchive.Folders {
		folder := &a.copyArchive.Folders[idx]
		if strings.HasPrefix(folder.Path, oldPath) && !a.isTempFolder(folder) {
			folder.Path = strings.Replace(folder.Path, oldPath, newPath, 1)
		}
	}
	a.moveFile(oldPath, newPath)
}

func (a Analyzer) moveFile(oldPath, newPath string) {
	for idx := range a.copyArchive.Files {
		file := &a.copyArchive.Files[idx]
		if strings.HasPrefix(file.Path, oldPath) && !a.isTempFile(file) {
			file.Path = strings.Replace(file.Path, oldPath, newPath, 1)
		}
	}
}

func (a Analyzer) moveTempFolder(oldPath, newPath string) {
	// fmt.Println("# rename from", oldPath, "to", newPath)
	for idx := range a.copyArchive.Folders {
		folder := &a.copyArchive.Folders[idx]
		if strings.HasPrefix(folder.Path, oldPath) && a.isTempFolder(folder) {
			folder.Path = strings.Replace(folder.Path, oldPath, newPath, 1)
			delete(a.tempFolders, folder)
		}
	}
	a.moveTempFile(oldPath, newPath)
}

func (a Analyzer) moveTempFile(oldPath, newPath string) {
	for idx := range a.copyArchive.Files {
		file := &a.copyArchive.Files[idx]
		if strings.HasPrefix(file.Path, oldPath) && a.isTempFile(file) {
			file.Path = strings.Replace(file.Path, oldPath, newPath, 1)
			delete(a.tempFiles, file)
		}
	}
}

func (a Analyzer) markFolderAsTemp(path string) {
	// fmt.Printf("# mark folder %s as temp\n", path)
	for idx := range a.copyArchive.Folders {
		folder := &a.copyArchive.Folders[idx]
		if strings.HasPrefix(folder.Path, path) {
			a.tempFolders[folder] = struct{}{}
		}
	}
	a.markFileAsTemp(path)
}

func (a Analyzer) markFileAsTemp(path string) {
	for idx := range a.copyArchive.Files {
		file := &a.copyArchive.Files[idx]
		if strings.HasPrefix(file.Path, path) {
			a.tempFiles[file] = struct{}{}
		}
	}
}

func (a Analyzer) isTempFolder(folder *types.Folder) bool {
	_, ok := a.tempFolders[folder]
	return ok
}

func (a Analyzer) isTempFile(file *types.File) bool {
	_, ok := a.tempFiles[file]
	return ok
}

func (a Analyzer) setAnalyzed(file *types.File) {
	if a.isAnalyzed(file) {
		panic("Already analyzed")
	}
	fmt.Println("set analyzed", file.Path, file.Hash)
	a.analyzed[file] = struct{}{}
}

func (a Analyzer) isAnalyzed(file *types.File) bool {
	_, ok := a.analyzed[file]
	return ok
}

func (a Analyzer) toString(archive *types.Archive) string {
	buf := &bytes.Buffer{}
	fmt.Fprintf(buf, "Archive: %s\nFolders:\n", archive.Base)
	for idx := range archive.Folders {
		folder := &archive.Folders[idx]
		fmt.Fprintf(buf, "  %s", folder.Path)

		if a.isTempFolder(folder) {
			fmt.Fprint(buf, "/t")
		}
		fmt.Fprintf(buf, ": %s\n", folder.Id)
	}
	fmt.Fprintln(buf, "Files:")
	for idx := range archive.Files {
		file := &archive.Files[idx]
		fmt.Fprintf(buf, "  %s", file.Path)

		if a.isTempFile(file) {
			fmt.Fprint(buf, " :t")
		}
		if a.isAnalyzed(file) {
			fmt.Fprint(buf, " :a")
		}
		fmt.Fprintf(buf, ": %s\n", file.Hash)
	}
	return buf.String()
}
