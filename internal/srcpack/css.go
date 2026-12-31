// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package srcpack

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

const cssNamespace = "orbit-css"

// esbuild scopes local names to the input filename. Give each stylesheet a
// stable basename even when different directories both contain "styles.css".
// The browser and Node builds then agree regardless of their other inputs.
func cssModules(build api.PluginBuild) {
	root, rootErr := filepath.Abs(build.InitialOptions.AbsWorkingDir)
	root = resolvedPath(root)
	build.OnResolve(api.OnResolveOptions{Filter: `\.css([?#].*)?$`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
		if args.PluginData == cssNamespace {
			return api.OnResolveResult{}, nil
		}
		// Let esbuild resolve package imports, aliases and relative paths.
		file := build.Resolve(args.Path, api.ResolveOptions{
			Kind: args.Kind, ResolveDir: args.ResolveDir, Importer: args.Importer,
			Namespace: args.Namespace, PluginData: cssNamespace, With: args.With,
		})
		if file.External || file.Namespace != "file" || len(file.Errors) != 0 {
			return api.OnResolveResult{}, nil
		}
		if rootErr != nil {
			return api.OnResolveResult{}, rootErr
		}
		relative, err := filepath.Rel(root, file.Path)
		if err != nil {
			return api.OnResolveResult{}, err
		}
		source := filepath.ToSlash(relative)
		sum := sha256.Sum256([]byte(source))
		return api.OnResolveResult{
			Namespace:  cssNamespace,
			Path:       fmt.Sprintf("%s/o%x.css", source, sum[:8]),
			PluginData: file.Path,
		}, nil
	})

	build.OnLoad(api.OnLoadOptions{Filter: ".*", Namespace: cssNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
		path := args.PluginData.(string)
		data, err := os.ReadFile(path)
		if err != nil {
			return api.OnLoadResult{}, err
		}
		source := string(data)
		return api.OnLoadResult{
			Contents: &source, Loader: api.LoaderLocalCSS,
			ResolveDir: filepath.Dir(path), WatchFiles: []string{path},
		}, nil
	})
}

// Keep the watcher and dependency report keyed by the real input path.
func sourcePath(name string) string {
	if strings.HasPrefix(name, cssNamespace+":") {
		return filepath.Dir(strings.TrimPrefix(name, cssNamespace+":"))
	}
	return filepath.Clean(name)
}
