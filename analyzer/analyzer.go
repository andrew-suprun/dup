package analyzer

import (
	"dup/types"
	"strings"
)

type Analyzer struct {
	originArchive *types.Archive
	copyArchive   *types.Archive
	analysis      *types.Analysis
	tempName      string
	analyzed      map[string]struct{}
	tempMove      map[string]struct{}
}

func Analyze(originArchive *types.Archive, copyArchive *types.Archive) *types.Analysis {
	analyzer := &Analyzer{
		originArchive: originArchive,
		copyArchive:   copyArchive,
		analysis:      &types.Analysis{},
		analyzed:      map[string]struct{}{},
		tempMove:      map[string]struct{}{},
	}

	analyzer.moveFolders()
	analyzer.collectIdentical()
	analyzer.purge()
	analyzer.moveAndCopy()

	return analyzer.analysis
}

func (a Analyzer) moveFolders() {
	for idx := range a.originArchive.Folders {
		originFolder := a.originArchive.Folders[idx]
		if originFolder.Id == "" {
			continue
		}

		copyFolderById := a.copyArchive.FindById(originFolder.Id)

		if copyFolderById != nil && copyFolderById.Path != originFolder.Path {
			copyFolderByPath := a.copyArchive.FindById(originFolder.Path)
			if copyFolderByPath != nil {
				*a.analysis = append(*a.analysis, types.MoveToTemp(copyFolderByPath.Path))
				a.TempMoveFolder(copyFolderByPath.Path)
			}
			if _, ok := a.tempMove[originFolder.Path]; ok {
				*a.analysis = append(*a.analysis, types.MoveFromTemp{From: copyFolderById.Path, To: originFolder.Path})
			} else {
				*a.analysis = append(*a.analysis, types.Move{From: copyFolderById.Path, To: originFolder.Path})
			}
			a.MoveFolder(copyFolderById.Path, originFolder.Path)

		}
	}
}

func (a Analyzer) MoveFolder(oldPath, newPath string) {
	for idx := range a.copyArchive.Folders {
		folder := &a.copyArchive.Folders[idx]
		if strings.HasPrefix(folder.Path, oldPath) {
			strings.Replace(folder.Path, oldPath, newPath, 1)
		}
	}
	a.MoveFile(oldPath, newPath)
}

func (a Analyzer) MoveFile(oldPath, newPath string) {
	for idx := range a.copyArchive.Files {
		file := &a.copyArchive.Files[idx]
		if strings.HasPrefix(file.Path, oldPath) {
			strings.Replace(file.Path, oldPath, newPath, 1)
		}
	}
}

func (a Analyzer) TempMoveFolder(path string) {
	for idx := range a.copyArchive.Folders {
		folder := &a.copyArchive.Folders[idx]
		if strings.HasPrefix(folder.Path, path) {
			a.tempMove[folder.Path] = struct{}{}
		}
	}
	a.TempMoveFile(path)
}

func (a Analyzer) TempMoveFile(path string) {
	for idx := range a.copyArchive.Files {
		file := &a.copyArchive.Files[idx]
		if strings.HasPrefix(file.Path, path) {
			a.tempMove[file.Path] = struct{}{}
		}
	}
}

func (a Analyzer) collectIdentical() {
	for idx := range a.originArchive.Files {
		originFile := &a.originArchive.Files[idx]
		copyFile := a.copyArchive.GetFile(originFile.Path)
		if copyFile != nil && originFile.Hash == copyFile.Hash && originFile.Size == copyFile.Size && originFile.ModTime.Equal(copyFile.ModTime) {
			a.analyzed[copyFile.Path] = struct{}{}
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
				a.analyzed[file.Path] = struct{}{}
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
		if copyFileByPath != nil {
			if _, ok := a.analyzed[copyFileByPath.Path]; !ok {
				*a.analysis = append(*a.analysis, types.MoveToTemp(copyFileByPath.Path))
				a.tempMove[copyFileByPath.Path] = struct{}{}
			}
		}
		for copyIdx := range a.copyArchive.Files {
			copyFile := &a.copyArchive.Files[copyIdx]
			if _, ok := a.analyzed[copyFile.Path]; !ok {
				*a.analysis = append(*a.analysis, types.Move{From: copyFile.Path, To: originFile.Path})
				a.analyzed[copyFile.Path] = struct{}{}
				continue mailLoop
			}
		}
		*a.analysis = append(*a.analysis, types.Copy(originFile.Path))
	}
}
