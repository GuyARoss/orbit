// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package internal

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/GuyARoss/orbit/internal/srcpack"
	srcpackmock "github.com/GuyARoss/orbit/internal/srcpack/mock"
	hotreloadmock "github.com/GuyARoss/orbit/pkg/hotreload/mock"
	"github.com/GuyARoss/orbit/pkg/jsparse"
	"github.com/GuyARoss/orbit/pkg/jsparse/mock"
)

func TestProcessChangeRequest_TooRecentlyProcessed(t *testing.T) {
	fn := "this_was_recently_processed.txt"

	s := devSession{
		lastBuild:   time.Now(),
		lastFile:    fn,
		SessionOpts: &SessionOpts{},
	}

	err := s.DoFileChangeRequest(fn, &ChangeRequestOpts{
		SafeFileTimeout: time.Second * 50,
	})

	if err == nil {
		t.Errorf("expected err file too recently processed")
	}
}

func TestDoChangeRequest_DirectFile(t *testing.T) {
	fn := "direct_file_thing"
	comp := &srcpackmock.MockPackedComponent{
		FilePath: "./test/",
		Depends:  []string{"./test/react.js"},
	}
	s := devSession{
		SessionOpts: &SessionOpts{
			BuildOpts: &BuildOpts{},
		},
		RootComponents: map[string]srcpack.PackComponent{
			fn: comp,
		},
		SourceMap: map[string][]string{},
	}

	hotReloader := &hotreloadmock.MockHotReload{
		Active: true,
	}
	err := s.DoFileChangeRequest(fn, &ChangeRequestOpts{
		SafeFileTimeout: time.Hour * 2,
		HotReload:       hotReloader,
		Parser: &mock.MockJSParser{
			ParseDocument: jsparse.NewEmptyDocument(),
			Err:           nil,
		},
	})

	if err != nil {
		t.Errorf("error should not have been thrown during direct file processing '%s'", err)
		return
	}

	if hotReloader.DidReload == false {
		t.Errorf("hot reloading did not occur after file processing")
	}

	if comp.WasRepacked == false {
		t.Errorf("packing did not occur during direct file processing")
		return
	}

	if len(s.SourceMap["./test/react.js"]) != 1 {
		t.Errorf("did not merge dependent trees")
		return
	}
}

func TestDoChangeRequest_IndirectFile(t *testing.T) {
	fn := "direct_file_thing"

	comp := &srcpackmock.MockPackedComponent{
		FilePath: "./test/",
		Depends:  []string{"./test/react.js"},
	}

	s := devSession{
		SessionOpts: &SessionOpts{
			BuildOpts: &BuildOpts{},
		},
		RootComponents: map[string]srcpack.PackComponent{
			"thing2": comp,
		},
		SourceMap: map[string][]string{
			fn: {"thing2"},
		},
	}

	hotReloader := &hotreloadmock.MockHotReload{
		Active: true,
	}

	err := s.DoFileChangeRequest(fn, &ChangeRequestOpts{
		SafeFileTimeout: time.Hour * 2,
		HotReload:       hotReloader,
		Parser: &mock.MockJSParser{
			ParseDocument: jsparse.NewDocument("./test", "react.jsx"),
			Err:           nil,
		},
	})

	if err != nil {
		t.Errorf("error should not have been thrown during indirect file processing '%s'", err)
	}

	if hotReloader.DidReload == false {
		t.Errorf("hot reloading did not occur after file processing")
	}

	if comp.WasRepacked == false {
		t.Errorf("packing did not occur during indirect file processing")
	}

	if len(s.SourceMap["./test/react.js"]) != 1 {
		t.Errorf("did not merge dependent trees")
	}
}

func TestDoChangeRequest_UnknownPage(t *testing.T) {
	fn := "pages/filename.jsx"

	s := devSession{
		SessionOpts: &SessionOpts{
			BuildOpts: &BuildOpts{OutDir: t.TempDir(), PackageName: "orbitgen"},
		},
		RootComponents: map[string]srcpack.PackComponent{},
		SourceMap:      map[string][]string{},
		packPage: func(path string) (srcpack.PackComponent, error) {
			return &srcpackmock.MockPackedComponent{FilePath: path, RealName: "Test"}, nil
		},
	}
	if err := os.Mkdir(filepath.Join(s.OutDir, s.PackageName), 0755); err != nil {
		t.Fatal(err)
	}
	hotReloader := &hotreloadmock.MockHotReload{}
	err := s.DoFileChangeRequest(fn, &ChangeRequestOpts{
		SafeFileTimeout: time.Hour * 2,
		HotReload:       hotReloader,
		Parser: &mock.MockJSParser{
			ParseDocument: jsparse.NewEmptyDocument(),
			Err:           nil,
		},
	})

	if err != nil {
		t.Errorf("error should not have been thrown during processing of an unknown page")
	}

	if len(s.RootComponents) != 1 {
		t.Errorf("page was not correctly identified")
	}
}

func TestNavigationRebuildsOnlyStalePages(t *testing.T) {
	page := &srcpackmock.MockPackedComponent{
		Key: "bundle", FilePath: "view.js", Depends: []string{"shared.js"},
	}
	s := devSession{
		SessionOpts:    &SessionOpts{BuildOpts: &BuildOpts{}},
		RootComponents: srcpack.PackComponentFileMap{"view.js": page},
		SourceMap:      srcpack.PackedComponentList{page}.SourceMap(),
		dirty:          make(map[string]bool),
	}
	hr := &hotreloadmock.MockHotReload{}
	opts := &ChangeRequestOpts{HotReload: hr}
	visit := func(wantReload bool) {
		t.Helper()
		page.WasRepacked, hr.DidReload = false, false
		if err := s.DoBundleKeyChangeRequest(page.Key, opts); err != nil {
			t.Fatal(err)
		}
		if page.WasRepacked != wantReload || hr.DidReload != wantReload {
			t.Fatalf("rebuilt=%t, reloaded=%t, want both %t", page.WasRepacked, hr.DidReload, wantReload)
		}
	}
	visit(false)
	for _, edit := range []string{"view.js", "shared.js"} {
		if err := s.DoFileChangeRequest(edit, opts); err != nil {
			t.Fatal(err)
		}
		if page.WasRepacked || hr.DidReload {
			t.Fatal("inactive page refreshed immediately")
		}
		visit(true)
		visit(false)
	}
}

func TestUnknownPageError(t *testing.T) {
	fn := "pages/filename.jsx"

	s := devSession{
		SessionOpts:    &SessionOpts{BuildOpts: &BuildOpts{}},
		RootComponents: map[string]srcpack.PackComponent{},
		SourceMap:      map[string][]string{},
		packPage: func(path string) (srcpack.PackComponent, error) {
			return nil, fmt.Errorf("failed to pack %s", path)
		},
	}
	hotReloader := &hotreloadmock.MockHotReload{}
	err := s.DoFileChangeRequest(fn, &ChangeRequestOpts{
		SafeFileTimeout: time.Hour * 2,
		HotReload:       hotReloader,
		Parser: &mock.MockJSParser{
			ParseDocument: jsparse.NewEmptyDocument(),
			Err:           nil,
		},
	})

	if err == nil {
		t.Errorf("error should have been thrown during invalid pack")
	}
}

func TestNew(t *testing.T) {
	ops := &SessionOpts{
		BuildOpts: &BuildOpts{
			NodeModulePath: t.TempDir() + "/node_module",
			PackageName:    "test",
			Mode:           "development",
			ApplicationDir: "",
			OutDir:         t.TempDir() + "/out",
			PublicPath:     t.TempDir() + "/publicdir",
		},
	}

	_, err := NewDevSession(context.TODO(), ops)
	if err == nil {
		t.Errorf("")
	}
}
