// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package srcpack

import (
	"context"
	"errors"
	"path/filepath"
	"sync"

	"github.com/GuyARoss/orbit/pkg/jsparse"
	"github.com/GuyARoss/orbit/pkg/webwrap"
	"github.com/evanw/esbuild/pkg/api"
)

type PackComponent interface {
	Repack() error
	Dispose()
	OriginalFilePath() string
	Dependencies() []string
	BundleKey() string
	ContentHash() string
	Name() string
	WebWrapper() webwrap.JSWebWrapper
	IsStaticResource() bool
	JsDocument() jsparse.JSDocument
}

// component that has been successfully ran, and output from a packing method.
// a component represents a source file that has a valid parser
type Component struct {
	webWrapper       webwrap.JSWebWrapper
	bundleKey        string
	contentHash      string
	dependencies     []string
	originalFilePath string
	webDir           string
	name             string
	m                sync.Mutex
	buildContext     api.BuildContext
	options          BundleOptions
	document         jsparse.JSDocument
}

// NewComponentOpts options for creating a new component
type NewComponentOpts struct {
	FilePath      string
	WebDir        string
	DefaultKey    string
	JSParser      jsparse.JSParser
	JSWebWrappers webwrap.JSWebWrapperList
	BundleOptions BundleOptions
}

var ErrInvalidComponentType = errors.New("invalid component type")
var ErrComponentNotExported = errors.New("component not exported")
var ErrParserError = errors.New("page can not be parsed")

// NewComponent creates a new component that represents a packaged & bundled web component
func NewComponent(ctx context.Context, opts *NewComponentOpts) (PackComponent, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	page, err := opts.JSParser.Parse(opts.FilePath, opts.WebDir)
	if err != nil {
		return nil, err
	}
	if page == nil {
		return nil, ErrParserError
	}
	if page.DefaultExport() == nil || page.DefaultExport().Name == "" {
		return nil, ErrComponentNotExported
	}
	wrapper := opts.JSWebWrappers.FindFirst(page)
	if wrapper == nil {
		return nil, ErrInvalidComponentType
	}
	key := opts.DefaultKey
	if key == "" {
		key = page.Key()
	}
	c := &Component{
		name:             page.Name(),
		bundleKey:        key,
		webWrapper:       wrapper,
		originalFilePath: opts.FilePath,
		webDir:           opts.WebDir,
		document:         page,
		options:          opts.BundleOptions,
	}
	if err := c.Repack(); err != nil {
		c.Dispose()
		return nil, err
	}
	return c, nil
}

func (s *Component) JsDocument() jsparse.JSDocument { return s.document }

// Only the React SSR renderer writes static HTML. Watched pages must use
// the live scripts even if a previous build left an HTML file on disk.
func (s *Component) IsStaticResource() bool {
	_, ssr := s.webWrapper.(*webwrap.ReactHydrate)
	return ssr && !s.options.Incremental && len(s.document.DefaultExport().Args) == 0
}

// Repack reuses the page's esbuild context. The entry imports the page by
// filename, so edits to the source do not require regenerating the wrapper.
func (s *Component) Repack() error {
	s.m.Lock()
	defer s.m.Unlock()
	if s.buildContext != nil {
		return s.writeBundle(s.buildContext.Rebuild())
	}
	entry, err := s.webWrapper.ClientEntry(s.document, s.bundleKey)
	if err != nil {
		return err
	}
	return s.bundle(entry)
}

func (s *Component) Dispose() {
	s.m.Lock()
	defer s.m.Unlock()
	if s.buildContext != nil {
		s.buildContext.Dispose()
		s.buildContext = nil
	}
}

// OriginalFilePath returns the original file path on the component
func (s *Component) OriginalFilePath() string { return s.originalFilePath }

// Dependencies returns the dependencies on the component
func (s *Component) Dependencies() []string {
	s.m.Lock()
	defer s.m.Unlock()
	return s.dependencies
}

// BundleKey returns the bundle key for the packed component
func (s *Component) BundleKey() string { return s.bundleKey }

// ContentHash changes when the production script (including its CSS) changes.
func (s *Component) ContentHash() string {
	s.m.Lock()
	defer s.m.Unlock()
	return s.contentHash
}

// Name returns the name of the component
func (s *Component) Name() string { return s.name }

// WebWrapper returns the instance of the webwrapper applied to the component
func (s *Component) WebWrapper() webwrap.JSWebWrapper { return s.webWrapper }

type PackComponentFileMap map[string]PackComponent

func (m PackComponentFileMap) Find(key string) PackComponent {
	return m[filepath.Clean(key)]
}

func (m PackComponentFileMap) FindBundleKey(key string) PackComponent {
	for _, c := range m {
		if c.BundleKey() == key {
			return c
		}
	}

	return nil
}

func (m PackComponentFileMap) Set(component PackComponent) {
	m[filepath.Clean(component.OriginalFilePath())] = component
}
