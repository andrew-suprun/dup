package analyzer

import (
	"dup/dump"
	"fmt"
	"reflect"
	"sort"
	"testing"
	"time"
)

func TestAnalysis(t *testing.T) {
	now4 := time.Now()
	var nilFolder *Folder

	origin := nilFolder.AddSubfolder("-origin-")
	x := origin.AddSubfolder("x")
	x.AddFile("xx", 1, now4, "hashX")
	x.AddFile("yy", 1, now4, "abc")
	x.AddFile("zz", 1, now4, "hashZ")
	a1 := x.AddSubfolder("a1")
	a2 := a1.AddSubfolder("a2")
	a2.AddFile("aa2", 1, now4, "hashZ")

	copy := nilFolder.AddSubfolder("-copy-")
	a := copy.AddSubfolder("a")
	b := a.AddSubfolder("b")
	b.AddFile("c.c", 1, now4, "hashX")
	c := b.AddSubfolder("c")
	d := c.AddSubfolder("d")
	d.AddFile("e.e", 1, now4, "hashX")
	x = copy.AddSubfolder("x")
	xx := x.AddSubfolder("xx")
	xx.AddFile("yy", 1, now4, "hashY")
	xx.AddFile("abc", 1, now4, "abc")
	xx.AddFile("zzz", 1, now4, "hashZ")

	analysis := Analyze(origin, copy, "tmp")
	sort.Slice(analysis.Move, func(i, j int) bool {
		return analysis.Move[i].From < analysis.Move[j].From
	})
	expected := &Analysis{
		Move: []Move{
			{From: "a/b/c.c", To: "tmp/a/b/c.c"},
			{From: "a/b/c/d/e.e", To: "x/xx"},
			{From: "x/xx", To: "x/xxtmp"},
			{From: "x/xx/yy", To: "tmp/x/xx/yy"},
			{From: "x/xxtmp/abc", To: "x/yy"},
			{From: "x/xxtmp/zzz", To: "x/zz"},
		},
		Copy: []string{"x/a1/a2/aa2"},
	}

	if !reflect.DeepEqual(expected, analysis) {
		fmt.Printf("expected: %s\ngot: %s\n", dump.Dump(expected), dump.Dump(analysis))
		t.FailNow()
	}
}
