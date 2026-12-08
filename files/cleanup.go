package files

import (
	"os"
	"path/filepath"
)

type folderMeta struct {
	name     string
	children []*folderMeta
	empty    bool
}

func CleanUp(base string, link Link) {
	link.Started()

	defer link.Finished()

	tree := collectStats(base, link)
	markNonEmptyParents(tree)
	clearEmpty(tree, link)
	// log.Println(dump.Dump(tree))
	link.Send(CleanedUp{Base: base})
}

func collectStats(base string, link Link) *folderMeta {
	tree := &folderMeta{name: base}
	recCollectStats(base, tree, link)
	return tree
}

func recCollectStats(path string, folder *folderMeta, link Link) {
	if link.ShoudStop() {
		return
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			child := &folderMeta{name: entry.Name(), empty: true}
			folder.children = append(folder.children, child)
			recCollectStats(filepath.Join(path, entry.Name()), child, link)
		} else if entry.Name() != ".DS_Store" {
			folder.empty = false
		}
	}
}

func markNonEmptyParents(folder *folderMeta) {
	for _, child := range folder.children {
		markNonEmptyParents(child)
		if !child.empty {
			folder.empty = false
		}
	}
}

func clearEmpty(base *folderMeta, link Link) {
	recClearEmpty("", base, link)
}

func recClearEmpty(path string, folder *folderMeta, link Link) {
	if link.ShoudStop() {
		return
	}
	childPath := filepath.Join(path, folder.name)
	if folder.empty {
		// log.Println("Empty", childPath)
		err := os.RemoveAll(childPath)
		if err != nil {
			return
		}
	} else {
		for _, child := range folder.children {
			recClearEmpty(childPath, child, link)
		}
	}
}
