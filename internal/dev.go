// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package internal

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/GuyARoss/orbit/internal/srcpack"
	dependtree "github.com/GuyARoss/orbit/pkg/depend_tree"
	"github.com/GuyARoss/orbit/pkg/hotreload"
	"github.com/GuyARoss/orbit/pkg/jsparse"
	parseerror "github.com/GuyARoss/orbit/pkg/parse_error"
)

// SessionOpts are options used for creating a new session
type SessionOpts struct {
	*BuildOpts
	HotReloadPort int
}

// devSession is the internal state for processing change requests during a development process
type devSession struct {
	mu sync.Mutex
	*SessionOpts

	RootComponents srcpack.PackComponentFileMap
	SourceMap      dependtree.DependencySourceMap
	packPage       func(string) (srcpack.PackComponent, error)
	dirty          map[string]bool
	lastFile       string
	lastBuild      time.Time
}

// ChangeRequestOpts options used for processing a change request
type ChangeRequestOpts struct {
	SafeFileTimeout time.Duration
	HotReload       hotreload.HotReloader
	Parser          jsparse.JSParser
}

var ErrFileTooRecentlyProcessed = errors.New("change not accepted, file too recently processed")

// Pages are built at startup. Only rebuild on navigation if a page changed
// while it was inactive.
func (s *devSession) DoBundleKeyChangeRequest(bundleKey string, opts *ChangeRequestOpts) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dirty[bundleKey] {
		return nil
	}
	component := s.RootComponents.FindBundleKey(bundleKey)
	if component == nil {
		return nil
	}
	return s.repack(component.OriginalFilePath(), opts, component)
}

// DoFileChangeRequest rebuilds the active pages affected by one edit.
func (s *devSession) DoFileChangeRequest(filePath string, opts *ChangeRequestOpts) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	filePath = filepath.Clean(filePath)
	if filePath == s.lastFile && time.Since(s.lastBuild) <= opts.SafeFileTimeout {
		return ErrFileTooRecentlyProcessed
	}

	if strings.Contains(filePath, ".orbit") {
		return nil
	}

	root := s.RootComponents.Find(filePath)
	if s.isPage(filePath, opts.Parser) {
		// Route declarations and exported page names are compiled into
		// Go. Check them even when the edited page is inactive in the browser.
		doc, err := opts.Parser.Parse(filePath, s.ApplicationDir)
		if errors.Is(err, os.ErrNotExist) {
			if root == nil {
				return nil
			}
			return s.updatePage(filePath, true)
		}
		if err != nil {
			return err
		}
		if root == nil || doc.DefaultExport() == nil || root.Name() != doc.Name() ||
			root.JsDocument().OrbitRoutePath() != doc.OrbitRoutePath() {
			return s.updatePage(filePath, false)
		}
	}

	// One import can be shared by active and inactive pages.
	var active srcpack.PackedComponentList
	queue := func(c srcpack.PackComponent) {
		if c == nil {
			return
		}
		if opts.HotReload.IsActiveBundle(c.BundleKey()) {
			active = append(active, c)
		} else {
			s.dirty[c.BundleKey()] = true
		}
	}
	queue(root)
	for _, source := range s.SourceMap.FindRoot(filePath) {
		queue(s.RootComponents.Find(source))
	}
	if len(active) == 0 {
		return nil
	}
	return s.repack(filePath, opts, active...)
}

// Refresh the dependency map and shared SSR entry once per edit.
func (s *devSession) repack(filePath string, opts *ChangeRequestOpts, active ...srcpack.PackComponent) error {
	for _, c := range active {
		if err := c.Repack(); err != nil {
			return parseerror.FromError(err, filePath)
		}
	}
	pages := make(srcpack.PackedComponentList, 0, len(s.RootComponents))
	for _, c := range s.RootComponents {
		pages = append(pages, c)
	}
	if err := s.refreshDependencies(pages); err != nil {
		return parseerror.FromError(err, filePath)
	}
	for _, c := range active {
		delete(s.dirty, c.BundleKey())
	}
	s.lastFile, s.lastBuild = filePath, time.Now()
	return parseerror.FromError(opts.HotReload.ReloadSignal(), filePath)
}

func (s *devSession) refreshDependencies(pages srcpack.PackedComponentList) error {
	s.SourceMap = pages.SourceMap()
	return srcpack.BuildServer(pages, srcpack.BundleOptions{Mode: s.Mode, NodeModuleDir: s.NodeModulePath})
}

func (s *devSession) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.RootComponents {
		c.Dispose()
	}
}

// Match the page discovery rules in BuildOpts.FindAllPages, including its
// one level of subdirectories. Other packages can have their own pages/ tree.
func (s *devSession) isPage(path string, parser jsparse.JSParser) bool {
	if s.PriorityEntry != "" {
		return path == filepath.Join(s.ApplicationDir, s.PriorityEntry)
	}
	dir := filepath.Dir(path)
	pages := filepath.Join(s.ApplicationDir, "pages")
	return (dir == pages || filepath.Dir(dir) == pages) && parser.CanParse(path)
}

// Replace the changed page while retaining incremental contexts for the rest.
// The resulting Go file writes go through the same watcher as handwritten code.
func (s *devSession) updatePage(file string, remove bool) error {
	previous := s.RootComponents.Find(file)
	pages := make(srcpack.PackedComponentList, 0, len(s.RootComponents)+1)
	for path, page := range s.RootComponents {
		if path != file {
			pages = append(pages, page)
		}
	}
	var replacement srcpack.PackComponent
	if !remove {
		path := file
		if previous != nil {
			path = previous.OriginalFilePath()
		}
		var err error
		replacement, err = s.packPage(path)
		if err != nil {
			return err
		}
		pages = append(pages, replacement)
	}

	if err := s.writePackage(pages, s.HotReloadPort); err != nil {
		if replacement != nil {
			replacement.Dispose()
		}
		return err
	}
	if previous != nil {
		delete(s.dirty, previous.BundleKey())
		previous.Dispose()
		delete(s.RootComponents, file)
	}
	if replacement != nil {
		s.RootComponents.Set(replacement)
		s.lastFile, s.lastBuild = file, time.Now()
	}
	return s.refreshDependencies(pages)
}

// NewDevSession builds the initial pages and retains their incremental contexts.
func NewDevSession(ctx context.Context, opts *SessionOpts) (*devSession, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	packer, err := opts.prepare(true)
	if err != nil {
		return nil, err
	}
	components, err := packer.PackMany(opts.FindAllPages(), nil)
	if err != nil {
		return nil, err
	}
	if err := opts.writePackage(components, opts.HotReloadPort); err != nil {
		components.Dispose()
		return nil, err
	}

	rootComponents := make(srcpack.PackComponentFileMap)
	for _, p := range components {
		rootComponents.Set(p)
	}

	return &devSession{
		SessionOpts:    opts,
		RootComponents: rootComponents,
		SourceMap:      components.SourceMap(),
		packPage:       packer.PackSingle,
		dirty:          make(map[string]bool),
	}, nil
}
