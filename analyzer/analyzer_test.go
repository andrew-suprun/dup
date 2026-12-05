package analyzer

import (
	"dup/types"
	"fmt"
	"testing"
	"time"
)

func TestAnalysis(t *testing.T) {
	now := time.Now()
	_ = now

	origin := &types.Archive{
		Base: "-origin-",
		Folders: types.Folders{
			{"a", "ha"},
			{"a/b", "hb"},
			{"a/b/c", "hc"},
			{"a/b/c/d", "hd"},
			{"a/b/c/d/e", "he"},
			{"a/b/c/d/e/f", "hf"},
			{"1", "h1"},
			{"1/2", "h2"},
			{"3", ""},
			{"3/g", "h3"},
			{"3/g/d", "h4"},
			{"h", ""},
			{"h/x", "h6"},
			{"x", "x"},
			{"y", "y"},
			{"z", "z"},
		},
		Files: types.Files{
			{"a/b/c/d/e/f/x.txt", 1, now, "111"},
			{"a/b/c/d/e/f/y.txt", 1, now, "333"},
			{"a/b/c/d/e/f/z.txt", 1, now, "444"},
			{"h/x/hx.txt", 1, now, "555"},
			{"x/xx", 1, now, "xxx"},
			{"y/yy", 1, now, "yyy"},
			{"z/zz", 1, now, "zzz"},
		},
	}

	copy := &types.Archive{
		Base: "-copy-",
		Folders: types.Folders{
			{"a", "ha"},
			{"a/b", "hb"},
			{"f", ""},
			{"f/g", "hc"},
			{"f/g/d", "hd"},
			{"h", ""},
			{"h/x", "hf"},
			{"1", "h1"},
			{"1/2", "h2"},
			{"1/2/3", "h3"},
			{"1/2/3/4", "h4"},
			{"1/2/3/4/5", "h5"},
			{"1/2/3/4/5/6", "h6"},
			{"x", "y"},
			{"y", "z"},
			{"z", "x"},
		},
		Files: types.Files{
			{"h/x/xx.txt", 1, now, "222"},
			{"h/x/y.txt", 1, now, "333"},
			{"h/x/zz.txt", 1, now, "444"},
			{"1/2/3/4/5/6/7.txt", 1, now, "555"},
			{"z/xx", 1, now, "xxx"},
			{"x/yy", 1, now, "yyy"},
			{"y/zz", 1, now, "zzz"},
		},
	}

	analysis := Analyze(origin, copy)

	expected := `Move From:      "f/g" To "a/b/c"
Move From:      "h/x" To "a/b/c/d/e/f"
Move From:      "1/2/3" To "3/g"
Move From:      "3/g/4" To "3/g/d"
Move From:      "3/g/d/5/6" To "h/x"
Move To Temp:   "x"
Move From:      "z" To "x"
Move To Temp:   "y"
Move From Temp: "x" To "y"
Move From Temp: "y" To "z"
Move From:      "a/b/c/d/e/f/zz.txt" To "a/b/c/d/e/f/z.txt"
Move From:      "h/x/7.txt" To "h/x/hx.txt"
Purge File:     "a/b/c/d/e/f/xx.txt"
Copy:           "a/b/c/d/e/f/x.txt"
`
	got := fmt.Sprint(analysis)

	if expected != got {
		fmt.Printf("\n----\nexpected:\n%s\n\ngot:\n%s\n", expected, got)
		t.FailNow()
	}
}
