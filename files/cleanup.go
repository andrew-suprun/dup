package files

import (
	"dup/types"
	"os"
	"path/filepath"
)

type Folder struct {
	Name     string
	Children []*Folder
	Empty    bool
}

func CleanUp(base string, events chan<- any, quit <-chan struct{}) {
	tree := collectStats(base, quit)
	markNonEmptyParents(tree)
	clearEmpty(tree, quit)
	// fmt.Println(dump.Dump(tree))
	events <- types.CleanedUp{Base: base}
}

func collectStats(base string, quit <-chan struct{}) *Folder {
	tree := &Folder{Name: base}
	recCollectStats(base, tree, quit)
	return tree
}

func recCollectStats(path string, folder *Folder, quit <-chan struct{}) {
	if shouldQuit(quit) {
		return
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		panic(err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			child := &Folder{Name: entry.Name(), Empty: true}
			folder.Children = append(folder.Children, child)
			recCollectStats(filepath.Join(path, entry.Name()), child, quit)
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

func clearEmpty(base *Folder, quit <-chan struct{}) {
	recClearEmpty("", base, quit)
}

func recClearEmpty(path string, folder *Folder, quit <-chan struct{}) {
	if shouldQuit(quit) {
		return
	}
	childPath := filepath.Join(path, folder.Name)
	if folder.Empty {
		// fmt.Println("Empty", childPath)
		err := os.RemoveAll(childPath)
		if err != nil {
			panic(err)
		}
	} else {
		for _, child := range folder.Children {
			recClearEmpty(childPath, child, quit)
		}
	}
}
