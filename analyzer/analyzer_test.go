package analyzer

import (
	"dup/types"
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestAnalysis(t *testing.T) {
	now := time.Now()
	_ = now

	origin := &types.Archive{
		Base: "-origin-",
		Folders: types.Folders{
			{"a/b/c/d", ""},
			{"x", "x"},
			{"y", "y"},
			{"z", "z"},
		},
		Files: types.Files{
			{"a/b/c/d/e.txt", 1, now, "111"},
			{"x/xx", 1, now, "xxx"},
			{"y/yy", 1, now, "yyy"},
			{"z/zz", 1, now, "zzz"},
		},
	}

	copy := &types.Archive{
		Base: "-copy-",
		Folders: types.Folders{
			{"a/b/c/d", ""},
			{"x", "y"},
			{"y", "z"},
			{"z", "x"},
		},
		Files: types.Files{
			{"a/b/c/d/e.txt", 1, now, "222"},
			{"z/xx", 1, now, "xxx"},
			{"x/yy", 1, now, "yyy"},
			{"y/zz", 1, now, "zzz"},
		},
	}

	analysis := Analyze(origin, copy)

	expected := &types.Analysis{
		types.MoveToTemp("x"),
		types.Move{"z", "x"},
		types.MoveToTemp("y"),
		types.MoveFromTemp{"x", "y"},
		types.MoveFromTemp{"y", "z"},
		types.PurgeFile("a/b/c/d/e.txt"),
		types.Copy("a/b/c/d/e.txt"),
	}

	if !reflect.DeepEqual(expected, analysis) {
		fmt.Printf("\n----\nexpected:\n%s\n\ngot:\n%s\n", expected, analysis)
		t.FailNow()
	}
}
