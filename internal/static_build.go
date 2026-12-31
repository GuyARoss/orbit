// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package internal

import (
	"github.com/GuyARoss/orbit/internal/srcpack"
	"github.com/GuyARoss/orbit/pkg/fsutils"
	ewrap "github.com/GuyARoss/orbit/pkg/webwrap/embed"
)

type StaticBuild struct {
	buildOpts      *BuildOpts
	staticBuildOut string
}

type ComponentStaticContext struct {
	StaticMap   map[ewrap.PageRender]bool
	Pages       map[ewrap.PageRender]*ewrap.DocumentRenderer
	BundlePaths map[ewrap.PageRender]string
}

func (opts *StaticBuild) createStaticContext(components srcpack.PackedComponentList) *ComponentStaticContext {
	staticMap := make(map[ewrap.PageRender]bool)
	pages := make(map[ewrap.PageRender]*ewrap.DocumentRenderer)
	bundlePaths := make(map[ewrap.PageRender]string)

	for _, c := range components {
		if !c.IsStaticResource() {
			continue
		}
		key := ewrap.PageRender(c.BundleKey())
		staticMap[key] = true
		pages[key] = ewrap.NewEmptyDocumentRenderer(c.WebWrapper().Stats().WebVersion)
		bundlePaths[key] = fsutils.LastPathIndex(c.OriginalFilePath()) + ".html"
	}

	return &ComponentStaticContext{
		StaticMap:   staticMap,
		Pages:       pages,
		BundlePaths: bundlePaths,
	}
}

// StaticBuild builds the given components into its static file (html) counterpart
// this method does not account for the javascript bundles that may be present in process
func (opts *StaticBuild) Build(components srcpack.PackedComponentList) error {
	staticCtx := opts.createStaticContext(components)

	if len(staticCtx.StaticMap) == 0 {
		return nil
	}

	doc := ewrap.DocFromFile(opts.buildOpts.PublicPath)

	defer ewrap.Close()
	ewrap.StartupTaskReactSSR(opts.staticBuildOut, staticCtx.Pages, staticCtx.StaticMap, staticCtx.BundlePaths, *doc)()

	return nil
}

func NewStaticBuild(buildOpts *BuildOpts, staticBuildOut string) *StaticBuild {
	return &StaticBuild{
		buildOpts:      buildOpts,
		staticBuildOut: staticBuildOut,
	}
}
