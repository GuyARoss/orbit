// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package libout

import (
	"strings"
	"testing"

	"github.com/GuyARoss/orbit/pkg/embedutils"
)

func TestGoParserParseLine(t *testing.T) {
	p := &goParser{}
	f := []struct {
		in              string
		out             string
		contextOfImport bool
		importIndex     int
	}{
		{
			out:             "",
			in:              `import "abs"`,
			contextOfImport: false,
			importIndex:     1,
		},
		{
			out:             "",
			in:              `import "cat"`,
			contextOfImport: false,
			importIndex:     2,
		},
		{
			out:             "",
			in:              `import (`,
			contextOfImport: true,
			importIndex:     2,
		},
		{
			out:             "",
			in:              `"face"`,
			contextOfImport: true,
			importIndex:     3,
		},
		{in: ")", importIndex: 3},
		{in: "// generated package", out: "// generated package", importIndex: 3},
		{in: `const msg = "important"`, out: `const msg = "important"`, importIndex: 3},
	}

	for i, ff := range f {
		o := p.parseLine(ff.in)
		if o != ff.out {
			t.Errorf("(%d) out expected '%s' got '%s'", i, ff.out, o)
		}
		if p.contextOfImport != ff.contextOfImport {
			t.Errorf("(%d) contextOfImport expected '%t' got '%t'", i, ff.contextOfImport, p.contextOfImport)
		}
		if len(p.imports) != ff.importIndex {
			t.Errorf("(%d) import count expected '%d' got '%d'", i, ff.importIndex, len(p.imports))
		}
	}
}

func TestGoParsedFileSerialize(t *testing.T) {
	p := &parsedGoFile{
		Body: "",
		Imports: []string{
			"1",
			"2",
			"3",
			"1", // duplicate import from a second renderer
			"4",
		},
	}

	expected := `import (
	"1"
	"2"
	"3"
	"4"
)
`
	o := p.Serialize()
	if o != expected {
		t.Errorf("expected '%s' got '%s'", expected, o)
	}
}

func TestEnvFile(t *testing.T) {
	group := &BundleGroup{
		pages: []*page{
			{
				name: "SomePage", bundleKey: "abc", contentHash: "123",
			},
			{
				name: "SomeSecondPage",
			},
		},
		wrapDocRender: make(map[string][]embedutils.FileReader),
		BundleGroupOpts: &BundleGroupOpts{
			BaseBundleOut: "SomeDirThing",
			PackageName:   "TestPackage",
			PublicDir:     "/directory/here",
			HotReloadPort: 2012,
		},
	}
	file, err := group.envFile()
	if err != nil {
		t.Error("did not expect error", err)
		return
	}

	got := file.Body
	for _, want := range []string{"SomePage", "SomeSecondPage", "var routeTable = map[PageRender]string{", `"abc": "?v=123"`} {
		if !strings.Contains(got, want) {
			t.Errorf("generated environment missing %q", want)
		}
	}
}
