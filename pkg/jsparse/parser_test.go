// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package jsparse

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultPageName(t *testing.T) {
	pn := defaultPageName("thing_stuff")
	if pn != "ThingStuff" {
		t.Error("default page name mismatch")
	}

	pn = defaultPageName("sff_m.js")
	if pn != "SffM" {
		t.Error("default page name mismatch")
	}
}

func TestPathToken(t *testing.T) {
	var tt = []struct {
		i string
		o rune
	}{
		{`import thing from "thing.js"`, '"'},
		{"disinvalid", '"'},
	}

	for i, d := range tt {
		got := pathToken(d.i)

		if got != d.o {
			t.Errorf("(%d) expected %c got %c", i, d.o, got)
		}
	}
}

func TestCanParse(t *testing.T) {
	var tt = []struct {
		i string
		o bool
	}{
		{`thing.jsx`, true},
		{"cat.css", false},
		{"widget.tsx", true},
		{"entry.ts", true},
		{"types.d.ts", false},
		{"tose.js", true},
	}

	j := &JSFileParser{}
	for i, d := range tt {
		got := j.CanParse(d.i)

		if got != d.o {
			t.Errorf("(%d) expected %t got %t", i, d.o, got)
		}
	}
}

func TestMetadataOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "page.tsx")
	source := `// orbit:route /hello
import React from "react"
const Hello = ({ name }) => <div>{name}</div>
export default Hello`
	if err := os.WriteFile(path, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	full, err := (&JSFileParser{}).Parse(path, dir)
	if err != nil {
		t.Fatal(err)
	}
	meta, err := (&JSFileParser{MetadataOnly: true}).Parse(path, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(full.Imports()) != 1 || len(full.Other()) == 0 || len(meta.Imports()) != 0 || len(meta.Other()) != 0 {
		t.Fatal("only full parsing should retain imports and source")
	}
	if meta.Name() != "Hello" || meta.Extension() != "tsx" || meta.OrbitRoutePath() != "/hello" ||
		meta.Key() != full.Key() || len(meta.DefaultExport().Args) == 0 {
		t.Fatal("missing page metadata")
	}
}
