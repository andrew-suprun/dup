package analyzer

import (
	"dup/files"
)

func CalculateActions(archives []*files.Archive, tempFolder, purgeFolder string) *files.Actions {
	result := &files.Actions{
		TempFilesPath: tempFolder,
		PurgeFilePath: purgeFolder,
	}

	copyActions := files.ArchiveCopies{Base: archives[0].Base}
	for i := 1; i < len(archives); i++ {
		copyBase := archives[i].Base
		moveActions := files.ArchiveActions{Base: copyBase}
		analysis := Analyze(archives[0], archives[i])

		for _, cmd := range *analysis {
			if copyCmd, ok := cmd.(files.Copy); ok {
				added := false
				for cmdIdx := range copyActions.CopyActions {
					existingCmd := &copyActions.CopyActions[cmdIdx]
					if copyCmd.Origin.Hash == existingCmd.Origin.Hash {
						existingCmd.CopyBases = append(existingCmd.CopyBases, copyBase)
						added = true
						break
					}
				}
				if !added {
					copyActions.CopyActions = append(copyActions.CopyActions, files.Copy{
						Origin:    copyCmd.Origin,
						CopyBases: []string{copyBase},
					})
				}
			} else {
				moveActions.FileActions = append(moveActions.FileActions, cmd)
			}
		}
		result.ArchivesMoves = append(result.ArchivesMoves, moveActions)
	}
	result.ArchiveCopies = copyActions

	return result
}
