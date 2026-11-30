package analyzer

import (
	"dup/types"
	"path/filepath"
	"slices"
)

type Analysis = types.Analysis
type Move = types.Move
type Folder = types.Folder
type Folders = types.Folders
type File = types.File
type Files = types.Files
type Id = string

func Analyze(originArchive *Folder, copyArchive *Folder, tempName string) *Analysis {
	analysis := &Analysis{}

	moveFolders(analysis, originArchive, copyArchive)
	removeIdentical(originArchive, copyArchive)
	purge(analysis, originArchive, copyArchive, tempName)
	tempMove(analysis, originArchive, copyArchive, tempName)
	moveAndCopy(analysis, originArchive, copyArchive)

	return analysis
}

func moveFolders(analysis *Analysis, originFolder, copyFolder *Folder) {
	copyById := map[Id]*Folder{}
	collectFoldersById(copyFolder, copyById)
	recMoveFolders(analysis, originFolder, copyById)
}

func recMoveFolders(analysis *Analysis, originFolder *Folder, copyById map[Id]*Folder) {
	if originFolder.Id != "" {
		if copyFolder, ok := copyById[originFolder.Id]; ok {
			if originFolder.Id == copyFolder.Id {
				originPath := filepath.Join(originFolder.Path()[1:]...)
				copyPath := filepath.Join(copyFolder.Path()[1:]...)
				if originPath != copyPath {
					analysis.Move = append(analysis.Move, Move{
						From: copyPath,
						To:   originPath,
					})
					copyFolder.Move(originFolder.Path()[1:])
				}
			}
		}
	}
	for _, originSubfolder := range originFolder.Subfolders {
		recMoveFolders(analysis, originSubfolder, copyById)
	}
}

func collectFoldersById(folder *Folder, byId Folders) {
	if folder.Id != "" {
		byId[folder.Id] = folder
	}
	for _, subfolder := range folder.Subfolders {
		collectFoldersById(subfolder, byId)
	}
}

func removeIdentical(originFolder, copyFolder *Folder) {
	for fileName, originFile := range originFolder.Files {
		copyFile := copyFolder.Files[fileName]
		if copyFile != nil && originFile.Hash == copyFile.Hash && originFile.Size == copyFile.Size && originFile.ModTime.Equal(copyFile.ModTime) {
			originFile.Remove()
			copyFile.Remove()
		}
	}
	for folderName, originSubfolder := range originFolder.Subfolders {
		copySubfolder := copyFolder.Subfolders[folderName]
		if copySubfolder != nil {
			removeIdentical(originSubfolder, copySubfolder)
		}
	}
}

func purge(analysis *Analysis, originFolder, copyFolder *Folder, tempName string) {
	originHashes := map[string]int{}
	copyHashes := map[string]int{}
	collectHashes(originFolder, originHashes)
	collectHashes(copyFolder, copyHashes)
	for hash, copyFiles := range copyHashes {
		if originFiles, ok := originHashes[hash]; ok {
			if copyFiles > originFiles {
				copyHashes[hash] = copyFiles - originFiles
			} else {
				delete(copyHashes, hash)
			}
		}
	}
	recPurge(analysis, copyFolder, copyHashes, tempName)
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
