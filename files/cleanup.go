package files

import (
	"dup/lifecycle"
	"dup/types"
	"os"
	"path/filepath"
)

type Folder struct {
	Name     string
	Children []*Folder
	Empty    bool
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
	events <- types.CleanedUp{Base: base}
}

func collectStats(base string, lc *lifecycle.Lifecycle) *Folder {
	tree := &Folder{Name: base}
	recCollectStats(base, tree, lc)
	return tree
}

func recCollectStats(path string, folder *Folder, lc *lifecycle.Lifecycle) {
	if lc.ShoudStop() {
		return
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			child := &Folder{Name: entry.Name(), Empty: true}
			folder.Children = append(folder.Children, child)
			recCollectStats(filepath.Join(path, entry.Name()), child, lc)
		} else if entry.Name() != ".DS_Store" {
			folder.Empty = false
		}
	}
}

func markNonEmptyParents(folder *Folder) {
	for _, child := range folder.Children {
		markNonEmptyParents(child)
		if !child.Empty {
			folder.Empty = false
		}
	}
}

func clearEmpty(base *Folder, lc *lifecycle.Lifecycle) {
	recClearEmpty("", base, lc)
}

func recClearEmpty(path string, folder *Folder, lc *lifecycle.Lifecycle) {
	if lc.ShoudStop() {
		return
	}
	childPath := filepath.Join(path, folder.Name)
	if folder.Empty {
		// log.Println("Empty", childPath)
		err := os.RemoveAll(childPath)
		if err != nil {
			return
		}
	} else {
		for _, child := range folder.Children {
			recClearEmpty(childPath, child, lc)
		}
	}
}
