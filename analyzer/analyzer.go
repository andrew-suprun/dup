package analyzer

import (
	"dup/types"
	"fmt"
	"strings"
)

type Analyzer struct {
	originArchive *types.Archive
	copyArchive   *types.Archive
	analysis      *types.Analysis
	tempName      string
	analyzed      map[string]struct{}
	tempFolders   map[*types.Folder]struct{}
	tempFiles     map[*types.File]struct{}
}

func Analyze(originArchive *types.Archive, copyArchive *types.Archive) *types.Analysis {
	analyzer := &Analyzer{
		originArchive: originArchive,
		copyArchive:   copyArchive,
		analysis:      &types.Analysis{},
		analyzed:      map[string]struct{}{},
		tempFolders:   map[*types.Folder]struct{}{},
		tempFiles:     map[*types.File]struct{}{},
	}

	analyzer.moveFolders()
	analyzer.collectIdentical()
	analyzer.purge()
	analyzer.moveAndCopy()

	return analyzer.analysis
}

func (a Analyzer) folderStr(folder *types.Folder) string {
	if a.isTempFolder(folder) {
		return fmt.Sprintf("%s-temp id: %s", folder.Path, folder.Id)
	} else {
		return fmt.Sprintf("%s id: %s", folder.Path, folder.Id)
	}
}

func (a Analyzer) moveFolders() {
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

func (a Analyzer) collectIdentical() {
	for idx := range a.originArchive.Files {
		originFile := &a.originArchive.Files[idx]
		copyFile := a.copyArchive.GetFile(originFile.Path)
		if copyFile != nil && originFile.Hash == copyFile.Hash && originFile.Size == copyFile.Size && originFile.ModTime.Equal(copyFile.ModTime) {
			a.setAnalyzed(copyFile.Path)
		}
	}
}

func (a Analyzer) purge() {
	hashCounts := map[string]int{}
	for idx := range a.copyArchive.Files {
		file := &a.copyArchive.Files[idx]
		hashCounts[file.Hash]++
	}
	for idx := range a.originArchive.Files {
		file := &a.originArchive.Files[idx]
		hashCounts[file.Hash]--
	}

	for hash, count := range hashCounts {
		if count <= 0 {
			continue
		}

		for idx := range a.copyArchive.Files {
			file := &a.copyArchive.Files[idx]
			if file.Hash == hash {
				*a.analysis = append(*a.analysis, types.PurgeFile(file.Path))
				a.setAnalyzed(file.Path)
				if count--; count == 0 {
					break
				}
				hashCounts[hash] = count
			}
		}
	}
}

func (a Analyzer) moveAndCopy() {
mailLoop:
	for idx := range a.originArchive.Files {
		originFile := &a.originArchive.Files[idx]
		copyFileByPath := a.copyArchive.GetFile(originFile.Path)
		if copyFileByPath != nil && !a.isAnalyzed(copyFileByPath.Path) {
			*a.analysis = append(*a.analysis, types.MoveToTemp(copyFileByPath.Path))
			// a.tempMove[copyFileByPath.Path] = struct{}{}
		}
		for copyIdx := range a.copyArchive.Files {
			copyFile := &a.copyArchive.Files[copyIdx]
			if !a.isAnalyzed(copyFile.Path) {
				*a.analysis = append(*a.analysis, types.Move{From: copyFile.Path, To: originFile.Path})
				a.setAnalyzed(copyFile.Path)
				continue mailLoop
			}
		}
		*a.analysis = append(*a.analysis, types.Copy(originFile.Path))
	}
}

func (a Analyzer) setAnalyzed(path string) {
	if a.isAnalyzed(path) {
		panic("Already analyzed")
	}
	a.analyzed[path] = struct{}{}
}

func (a Analyzer) isAnalyzed(path string) bool {
	_, ok := a.analyzed[path]
	if ok {
		fmt.Println(path, "analyzed")
	} else {
		fmt.Println(path, "not analyzed")
	}
	return ok
}
