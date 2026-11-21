package analyzer

import (
	"dup/dump"
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestPurge(t *testing.T) {
	now := time.Now()
	var nilFolder *Folder

	origin := nilFolder.AddSubfolder("-origin-")

	copy := nilFolder.AddSubfolder("-copy-")
	a := copy.AddSubfolder("a")
	b := a.AddSubfolder("b")
	b.AddFile("c.c", 1, now, "c.c-hash")
	c := b.AddSubfolder("c")
	d := c.AddSubfolder("d")
	d.AddFile("e.e", 1, now, "e.e-hash")

	analysis := Analyze(origin, copy, "tmp")
	expected := &Analysis{
		Move: []Move{
			{From: "-copy-/a/b/c.c", To: "-copy-/tmp/a/b/c.c"},
			{From: "-copy-/a/b/c/d/e.e", To: "-copy-/tmp/a/b/c/d/e.e"},
		},
	}

	if !reflect.DeepEqual(expected, analysis) {
		fmt.Printf("expected: %s\ngot: %s\n", dump.Dump(expected), dump.Dump(analysis))
		t.FailNow()
	}
}

func TestMove(t *testing.T) {
	now := time.Now()
	var nilFolder *Folder

	origin := nilFolder.AddSubfolder("-origin-")
	a := origin.AddSubfolder("a")
	b := a.AddSubfolder("b")
	c := b.AddSubfolder("c")
	c.AddFile("d.d", 1, now, "d.d-hash")
	c.Id = "ID"

	copy := nilFolder.AddSubfolder("-copy-")
	e := copy.AddSubfolder("e")
	e.AddFile("d.d", 1, now, "d.d-hash")
	e.Id = "ID"

	analysis := Analyze(origin, copy, "tmp")
	expected := &Analysis{
		Move: []Move{
			{From: "e", To: "a/b/c"},
		},
	}

	if !reflect.DeepEqual(expected, analysis) {
		fmt.Printf("expected: %s\ngot: %s\n", dump.Dump(expected), dump.Dump(analysis))
		t.FailNow()
	}
}
