package analyzer

import (
	"dup/types"
	"path/filepath"
	"slices"
)

type Analyzer struct {
	originArchive *types.Archive
	copyArchive   *types.Archive
	analysis      *types.Analysis
	tempName      string
	identical     map[string]struct{}
}

func Analyze(originArchive *types.Archive, copyArchive *types.Archive) *types.Analysis {
	analyzer := &Analyzer{
		originArchive: originArchive,
		copyArchive:   copyArchive,
		analysis:      &types.Analysis{},
		identical:     map[string]struct{}{},
	}

	analyzer.moveFolders()

	analyzer.collectIdentical()
	analyzer.purge()
	moveAndCopy(analysis, originArchive, copyArchive)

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
				tempPath := filepath.Join(copyFolderByPath.Path, a.tempName)
				*a.analysis = append(*a.analysis, types.Move{From: copyFolderByPath.Path, To: tempPath})
				a.copyArchive.MoveFolder(copyFolderByPath, tempPath)
			}
			*a.analysis = append(*a.analysis, types.Move{From: copyFolderById.Path, To: originFolder.Path})
			a.copyArchive.MoveFolder(copyFolderById, originFolder.Path)

		}
	}
}

func (a Analyzer) collectIdentical() {

	for idx := range a.originArchive.Files {
		originFile := &a.originArchive.Files[idx]
		copyFile := a.copyArchive.GetFile(originFile.Path)
		if copyFile != nil && originFile.Hash == copyFile.Hash && originFile.Size == copyFile.Size && originFile.ModTime.Equal(copyFile.ModTime) {
			a.identical[copyFile.Path] = struct{}{}
		}
	}
}

func (a Analyzer) purge() {
	originHashes := map[string]int{}
	copyHashes := map[string]int{}
	collectHashes(a.originArchive.Files, originHashes)
	collectHashes(a.copyArchive.Files, copyHashes)
	for idx := range a.copyArchive.Files {
		copyFile := &a.copyArchive.Files[idx]
		if file.Hash
	}
	for copyFiles > originFiles {
		copyFiles--

	}
}

func recPurge(analysis *Analysis, folder *Folder, hashes map[string]int, tempName string) {
	for _, file := range folder.Files {
		if files, ok := hashes[file.Hash]; files > 0 && ok {
			purgeFolder := []string{tempName}
			purgeFolder = append(purgeFolder, file.Path()[1:]...)
			analysis.Move = append(analysis.Move, Move{
				From: filepath.Join(file.Path()[1:]...),
				To:   filepath.Join(purgeFolder...),
			})
			file.Remove()
			hashes[file.Hash] -= 1
		}
	}
	for _, subfolder := range folder.Subfolders {
		recPurge(analysis, subfolder, hashes, tempName)
	}
}

func collectHashes(folder *Folder, hashes map[string]int) {
	for _, file := range folder.Files {
		hashes[file.Hash] += 1
	}
	for _, subfolder := range folder.Subfolders {
		collectHashes(subfolder, hashes)
	}
}

func tempMove(analysis *Analysis, originFolder, copyFolder *Folder, tempName string) {
	for _, file := range originFolder.Files {
		if folder, ok := copyFolder.Subfolders[file.Name]; ok {
			folderPath := folder.Path()[1:]
			tempFolderPath := slices.Clone(folderPath)
			tempFolderPath[len(tempFolderPath)-1] = folder.Name + tempName

			analysis.Move = append(analysis.Move, Move{
				From: filepath.Join(folderPath...),
				To:   filepath.Join(tempFolderPath...),
			})
			folder.Move(tempFolderPath)
		}
		if file, ok := copyFolder.Files[file.Name]; ok {
			filePath := file.Path()[1:]
			tempFilePath := slices.Clone(filePath)
			tempFilePath[len(tempFilePath)-1] = file.Name + tempName

			analysis.Move = append(analysis.Move, Move{
				From: filepath.Join(filePath...),
				To:   filepath.Join(tempFilePath...),
			})
			file.Move(tempFilePath)
		}
	}
	for name, originSubfolder := range originFolder.Subfolders {
		if copySubfolder, ok := copyFolder.Subfolders[name]; ok {
			tempMove(analysis, originSubfolder, copySubfolder, tempName)
		}
	}
}

func moveAndCopy(analysis *Analysis, originFolder, copyFolder *Folder) {
	for _, originFile := range originFolder.Files {
		originPath := originFile.Path()[1:]
		copyFile := copyFolder.FindByHash(originFile.Hash)
		if copyFile == nil {
			analysis.Copy = append(analysis.Copy, filepath.Join(originPath...))
		} else {
			copyPath := copyFile.Path()[1:]
			analysis.Move = append(analysis.Move, Move{
				From: filepath.Join(copyPath...),
				To:   filepath.Join(originPath...),
			})
			copyFile.Remove()
		}
		originFile.Remove()
	}
	for _, subfolder := range originFolder.Subfolders {
		moveAndCopy(analysis, subfolder, copyFolder)
	}
}
