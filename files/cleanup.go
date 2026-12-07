package files

import (
	"dup/lifecycle"
	"os"
	"path/filepath"
)

type folderMeta struct {
	name     string
	children []*folderMeta
	empty    bool
}

func CleanUp(base string, events chan<- any, lc *lifecycle.Lifecycle) {
	lc.Started()

	defer func() {
		lc.Done()
	}()

	tree := collectStats(base, lc)
	markNonEmptyParents(tree)
	clearEmpty(tree, lc)
	// log.Println(dump.Dump(tree))
	events <- CleanedUp{Base: base}
}

func collectStats(base string, lc *lifecycle.Lifecycle) *folderMeta {
	tree := &folderMeta{name: base}
	recCollectStats(base, tree, lc)
	return tree
}

func recCollectStats(path string, folder *folderMeta, lc *lifecycle.Lifecycle) {
	if lc.ShoudStop() {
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
			recCollectStats(filepath.Join(path, entry.Name()), child, lc)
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

func clearEmpty(base *folderMeta, lc *lifecycle.Lifecycle) {
	recClearEmpty("", base, lc)
}

func recClearEmpty(path string, folder *folderMeta, lc *lifecycle.Lifecycle) {
	if lc.ShoudStop() {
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
			recClearEmpty(childPath, child, lc)
		}
	}
}
