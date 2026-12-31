// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package srcpack

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/GuyARoss/orbit/pkg/webwrap"
	"github.com/evanw/esbuild/pkg/api"
)

//go:embed react_ssr.js
var reactServer string

// BuildServer compiles a single Node entry for the experimental React renderer.
// It is separate from browser output and is never served under /p/.
func BuildServer(components PackedComponentList, options BundleOptions) error {
	var entry strings.Builder
	for i, c := range components {
		if _, ok := c.WebWrapper().(*webwrap.ReactHydrate); !ok {
			continue
		}
		path, err := filepath.Abs(c.OriginalFilePath())
		if err != nil {
			return err
		}
		fmt.Fprintf(&entry, "import Page%d from %q\npages.set(%q, Page%d)\n", i, filepath.ToSlash(path), c.BundleKey(), i)
	}
	if entry.Len() == 0 {
		return nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	opts := options.buildOptions()
	opts.Stdin = &api.StdinOptions{
		Contents:   "const pages = new Map()\n" + entry.String() + reactServer,
		ResolveDir: cwd,
	}
	opts.Platform = api.PlatformNode
	opts.Format = api.FormatCommonJS
	opts.External = []string{"@grpc/grpc-js", "@grpc/proto-loader"}
	opts.Outfile = ".orbit/base/pages/react_ssr.cjs"
	result := api.Build(opts)
	if len(result.Errors) > 0 {
		return buildError(result.Errors)
	}
	// The server build may also produce one combined stylesheet. Each page
	// uses its own browser build's CSS so unrelated styles never leak in.
	for _, file := range result.OutputFiles {
		if filepath.Ext(file.Path) == ".cjs" {
			return os.WriteFile(file.Path, file.Contents, 0644)
		}
	}
	return fmt.Errorf("missing React server bundle")
}
