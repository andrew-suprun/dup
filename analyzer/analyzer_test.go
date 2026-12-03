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
		},
		Files: types.Files{
			{"a/b/c/d/e.txt", 1, now, "111"},
		},
	}

	copy := &types.Archive{
		Base: "-copy-",
		Folders: types.Folders{
			{"a/b/c/d", ""},
		},
		Files: types.Files{
			{"a/b/c/d/e.txt", 1, now, "222"},
		},
	}

	analysis := Analyze(origin, copy)

	expected := &types.Analysis{}

	if !reflect.DeepEqual(expected, analysis) {
		fmt.Printf("expected:\n%s\n\ngot:\n%s\n", expected, analysis)
		t.FailNow()
	}
}
