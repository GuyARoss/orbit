// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package srcpack

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/GuyARoss/orbit/pkg/jsparse"
	"github.com/GuyARoss/orbit/pkg/jsparse/mock"
	"github.com/GuyARoss/orbit/pkg/webwrap"
	webwrapmock "github.com/GuyARoss/orbit/pkg/webwrap/mock"
)

func TestNewComponent_BundleKey(t *testing.T) {
	tt := []struct {
		s *NewComponentOpts
		k string
	}{
		{&NewComponentOpts{
			FilePath:      testEntry(t),
			BundleOptions: BundleOptions{OutDir: t.TempDir()},
			WebDir:        "./webDir",
			DefaultKey:    "thing",
			JSParser: &mock.MockJSParser{
				Err:           nil,
				ParseDocument: mock.NewMockJSDocument("test", "jsx", "test"),
			},
			JSWebWrappers: []webwrap.JSWebWrapper{&webwrapmock.MockWrapper{Satisfy: true, FailBundle: false}},
		}, "thing"},
	}

	for _, d := range tt {
		c, err := NewComponent(context.TODO(), d.s)

		if err != nil {
			t.Error("error should not be thrown")
		}

		if c.BundleKey() != d.k {
			t.Errorf("expected %s got %s", d.k, c.BundleKey())
		}
	}
}

func TestNewComponent_Failures(t *testing.T) {
	tt := []struct {
		s *NewComponentOpts
	}{
		// cannot parse initial doc failure
		{&NewComponentOpts{JSParser: &jsparse.JSFileParser{}}},

		// bad web wrap
		{&NewComponentOpts{JSParser: &mock.MockJSParser{
			Err:           nil,
			ParseDocument: mock.NewMockJSDocument("test", "jsx", "test"),
		}}},

		// bundler failure
		{&NewComponentOpts{
			JSParser: &mock.MockJSParser{
				Err:           nil,
				ParseDocument: mock.NewMockJSDocument("test", "jsx", "test"),
			},
			JSWebWrappers: []webwrap.JSWebWrapper{&webwrapmock.MockWrapper{Satisfy: true, FailBundle: true}},
		}},

		// default export is not present
		{&NewComponentOpts{JSParser: &mock.MockJSParser{
			Err:           nil,
			ParseDocument: mock.NewMockJSDocument("test", "jsx", ""),
		},
			JSWebWrappers: []webwrap.JSWebWrapper{&webwrapmock.MockWrapper{Satisfy: true, FailBundle: true}},
		}},
	}

	for i, d := range tt {
		_, err := NewComponent(context.TODO(), d.s)
		if err == nil {
			t.Errorf("(%d) expected failure upon component creation '%s'", i, err)
		}
	}
}

func TestComponentLookupNormalizesPaths(t *testing.T) {
	page := &Component{originalFilePath: "./pages/example.jsx"}
	pages := make(PackComponentFileMap)
	pages.Set(page)
	if pages.Find("pages/nested/../example.jsx") != page {
		t.Error("expected equivalent paths to identify the same component")
	}
}

func TestFindBundleKey(t *testing.T) {
	m := PackComponentFileMap{
		"test":    &Component{bundleKey: "something", name: "Working"},
		"test123": &Component{bundleKey: "notsomething", name: "Broken"},
	}

	if m.FindBundleKey("something").Name() != "Working" {
		t.Errorf("did not return correct component got '%s'", m.FindBundleKey("something").Name())
		return
	}

	if m.FindBundleKey("do_not_exist") != nil {
		t.Errorf("did not return correct component")
		return
	}
}

func TestRepack(t *testing.T) {
	comp, err := NewComponent(context.TODO(), &NewComponentOpts{
		FilePath:      testEntry(t),
		BundleOptions: BundleOptions{OutDir: t.TempDir()},
		WebDir:        "./webDir",
		DefaultKey:    "thing",
		JSParser: &mock.MockJSParser{
			Err:           nil,
			ParseDocument: mock.NewMockJSDocument("test", "jsx", "test"),
		},
		JSWebWrappers: []webwrap.JSWebWrapper{&webwrapmock.MockWrapper{Satisfy: true, FailBundle: false}},
	})
	if err != nil {
		t.Errorf("error should not be thrown '%s'", err)
		return
	}

	err = comp.Repack()
	if err != nil {
		t.Errorf("error should not be thrown during repack '%s'", err)
		return
	}
}

func testEntry(t *testing.T) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "test.js")
	if err := os.WriteFile(file, []byte("export default () => {}"), 0644); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestStaticHTMLReuse(t *testing.T) {
	doc := jsparse.NewEmptyDocument()
	c := Component{document: doc, webWrapper: &webwrap.ReactCSR{}}
	if c.IsStaticResource() {
		t.Fatal("client-only pages must ignore HTML left by a previous SSR build")
	}
	c.webWrapper = &webwrap.ReactHydrate{}
	if !c.IsStaticResource() {
		t.Fatal("expected static HTML for SSR without props")
	}
	c.options.Incremental = true
	if c.IsStaticResource() {
		t.Fatal("dev sessions must use the current reload client")
	}
	c.options.Incremental = false
	doc.DefaultExport().Args = []string{"props"}
	if c.IsStaticResource() {
		t.Fatal("server pages with props must render per request")
	}
}
