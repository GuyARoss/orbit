// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package libout

import (
	"sort"
	"strings"

	"github.com/GuyARoss/orbit/internal/assets"
	"github.com/GuyARoss/orbit/internal/srcpack"
	"github.com/GuyARoss/orbit/pkg/embedutils"
)

type BundleGroupOpts struct {
	PackageName   string
	BaseBundleOut string
	BundleMode    string
	PublicDir     string
	HotReloadPort int
}

type page struct {
	name             string
	bundleKey        string
	contentHash      string
	wrapVersion      string
	filePath         string
	isStaticResource bool
}

type FilePathOpts struct {
	TestFile string
	HTTPFile string
	EnvFile  string
}

type BundleGroup struct {
	*BundleGroupOpts

	pages            []*page
	componentBodyMap map[string][]string
	wrapDocRender    map[string][]embedutils.FileReader
	routeTable       map[string]string
}

// New collects the renderers and routes for one snapshot of the pages.
func New(opts *BundleGroupOpts, components srcpack.PackedComponentList) *BundleGroup {
	group := &BundleGroup{
		BundleGroupOpts:  opts,
		componentBodyMap: make(map[string][]string),
		wrapDocRender:    make(map[string][]embedutils.FileReader),
		routeTable:       make(map[string]string),
	}
	seen := make(map[string]bool)
	for _, c := range components {
		name := c.Name()
		name = strings.ToUpper(name[:1]) + name[1:]
		if !strings.Contains(name, "Page") {
			name += "Page"
		}

		wrapper := c.WebWrapper()
		version := wrapper.Version()
		if _, ok := group.wrapDocRender[version]; !ok {
			group.componentBodyMap[version] = wrapper.RequiredBodyDOMElements()
			group.wrapDocRender[version] = wrapper.HydrationFile()
		}
		if route := c.JsDocument().OrbitRoutePath(); route != "" {
			group.routeTable[name] = route
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		group.pages = append(group.pages, &page{
			name:             name,
			bundleKey:        c.BundleKey(),
			contentHash:      c.ContentHash(),
			wrapVersion:      version,
			filePath:         c.OriginalFilePath(),
			isStaticResource: c.IsStaticResource(),
		})
	}
	sort.Slice(group.pages, func(i, j int) bool {
		return strings.ToLower(group.pages[i].name) > strings.ToLower(group.pages[j].name)
	})
	return group
}

func (bg *BundleGroup) WriteLibout(paths FilePathOpts) error {
	env, err := bg.envFile()
	if err != nil {
		return err
	}
	if err := env.Write(paths.EnvFile); err != nil {
		return err
	}
	for _, file := range []struct {
		src  assets.File
		path string
	}{
		{assets.PrimaryPackage, paths.HTTPFile},
		{assets.Tests, paths.TestFile},
	} {
		body, err := parseFile(file.src)
		if err != nil {
			return err
		}
		out := GOLibFile{PackageName: bg.PackageName, Body: body.Serialize()}
		if err := out.Write(file.path); err != nil {
			return err
		}
	}
	return nil
}
