package files

import (
	"crypto/rand"
	"fmt"
)

func SetFolderIds(originBase string, archives map[string]*Archive, link Link) {
	defer link.Send(FolderIdsSet{})

	originFolder := archives[originBase]
	for originIdx := range originFolder.Folders {
		if link.ShoudStop() {
			return
		}
		originFolder := &originFolder.Folders[originIdx]

		if originFolder.Id == "" {
			originFolder.Id = rand.Text()
			setMeta(originFolder.Path, fmt.Sprintf("%s,%s", folderMetaVersion, originFolder.Id))
		}

		for base, archive := range archives {
			if base == originBase {
				continue
			}
			for copyIdx := range archive.Folders {
				copyFolder := &archive.Folders[copyIdx]
				if originFolder.Path == copyFolder.Path && copyFolder.Id != originFolder.Id {
					setMeta(copyFolder.Path, fmt.Sprintf("%s,%s", folderMetaVersion, originFolder.Id))
				}
			}
		}
	}
}
