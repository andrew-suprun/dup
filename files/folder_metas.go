package files

// func SetFolderIds(originBase string, archives map[string]*types.Folder, events chan<- any, quit <-chan struct{}) {
// 	defer func() {
// 		events <- types.FolderIdsSet{}
// 	}()
// 	recSetFolderIds(originBase, archives, quit)
// }

// func recSetFolderIds(originBase string, folders map[string]*types.Folder, quit <-chan struct{}) {
// 	originFolder := folders[originBase]

// 	if originFolder.Id == "" {
// 		originFolder.Id = rand.Text()
// 		path := filepath.Join(originFolder.Path()...)
// 		setMeta(path, fmt.Sprintf("%s,%s", folderMetaVersion, originFolder.Id))
// 	}

// 	for base, folder := range folders {
// 		if base != originBase && (folder == nil || originFolder.Id != folder.Id) {
// 			segments := originFolder.Path()
// 			segments[0] = base
// 			path := filepath.Join(segments...)
// 			setMeta(path, fmt.Sprintf("%s,%s", folderMetaVersion, originFolder.Id))
// 		}
// 	}

// 	for name := range originFolder.Subfolders {
// 		subfolders := map[string]*types.Folder{}
// 		for base, folder := range folders {
// 			if folder != nil {
// 				subfolders[base] = folder.Subfolders[name]
// 			} else {
// 				subfolders[base] = nil
// 			}
// 		}
// 		recSetFolderIds(originBase, subfolders, quit)
// 	}
// }
