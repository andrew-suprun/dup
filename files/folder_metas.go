package files

import (
	"crypto/rand"
	"fmt"
	"path/filepath"
)

func SetFolderIds(archives []*Archive, link Link) {
	defer link.Send(FolderIdsSet{})

	originArchive := archives[0]
	for originIdx := range originArchive.Folders {
		if link.ShoudStop() {
			return
		}
		originFolder := &originArchive.Folders[originIdx]

		if originFolder.Id == "" {
			originPath := filepath.Join(originArchive.Base, originFolder.Path)
			originFolder.Id = rand.Text()
			setMeta(originPath, fmt.Sprintf("%s,%s", folderMetaVersion, originFolder.Id))
		}

		for _, copyArchive := range archives[1:] {
			copyPath := filepath.Join(copyArchive.Base, originFolder.Path)
			setMeta(copyPath, fmt.Sprintf("%s,%s", folderMetaVersion, originFolder.Id))
		}
	}
}
