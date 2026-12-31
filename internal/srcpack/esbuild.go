// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package srcpack

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/GuyARoss/orbit/pkg/webwrap"
	"github.com/evanw/esbuild/pkg/api"
)

type BundleOptions struct {
	Mode          string
	NodeModuleDir string
	OutDir        string
	Incremental   bool
	Standalone    bool
}

func (b BundleOptions) buildOptions() api.BuildOptions {
	production := b.Mode == "production"
	mode := "development"
	if production {
		mode = "production"
	}
	opts := api.BuildOptions{
		Bundle: true,
		Define: map[string]string{"process.env.NODE_ENV": strconv.Quote(mode)},
		JSX:    api.JSXAutomatic,
		Target: api.ES2018,
		Loader: map[string]api.Loader{
			".js":   api.LoaderJSX,
			".css":  api.LoaderLocalCSS,
			".html": api.LoaderText,
		},
		// Identifier minification also renames CSS locals independently per
		// bundle. Minify JavaScript identifiers after CSS names are fixed.
		Plugins:          []api.Plugin{{Name: cssNamespace, Setup: cssModules}},
		MinifySyntax:     production,
		MinifyWhitespace: production,
		LogLevel:         api.LogLevelSilent,
	}
	if b.NodeModuleDir != "" {
		opts.NodePaths = []string{b.NodeModuleDir}
	}
	return opts
}

func buildError(messages []api.Message) error {
	return errors.New(strings.TrimSpace(strings.Join(api.FormatMessages(messages, api.FormatMessagesOptions{
		Kind: api.ErrorMessage,
	}), "\n")))
}

// Import the original module so esbuild resolves relative imports from their
// real locations and reports errors against the user's source file.
func (s *Component) bundle(entry string) error {
	dir, err := filepath.Abs(filepath.Dir(s.originalFilePath))
	if err != nil {
		return err
	}
	opts := s.options.buildOptions()
	opts.Stdin = &api.StdinOptions{
		Contents: fmt.Sprintf(`import Page from %q
const props = JSON.parse(document.getElementById("orbit_manifest")?.textContent || "{}")
%s`, "./"+filepath.Base(s.originalFilePath), entry),
		ResolveDir: dir,
		Loader:     api.LoaderJSX,
	}
	opts.Outfile = s.outputPath()
	opts.Metafile = true
	opts.Format = api.FormatIIFE
	if !s.options.Incremental {
		return s.writeBundle(api.Build(opts))
	}
	ctx, ctxErr := api.Context(opts)
	if ctxErr != nil {
		return buildError(ctxErr.Errors)
	}
	s.buildContext = ctx
	return s.writeBundle(ctx.Rebuild())
}

func (s *Component) outputPath() string {
	return filepath.Join(s.options.OutDir, s.bundleKey+".js")
}

func (s *Component) writeBundle(result api.BuildResult) error {
	if len(result.Errors) > 0 {
		return buildError(result.Errors)
	}

	deps, err := bundleDependencies(result.Metafile, s.originalFilePath, s.webDir, s.options.NodeModuleDir)
	if err != nil {
		return err
	}
	var js, css []byte
	for _, file := range result.OutputFiles {
		switch filepath.Ext(file.Path) {
		case ".js":
			js = file.Contents
		case ".css":
			css = file.Contents
		}
	}
	if len(js) == 0 {
		return fmt.Errorf("missing JavaScript output for %s", s.originalFilePath)
	}
	if s.options.Mode == "production" {
		result := api.Transform(string(js), api.TransformOptions{
			MinifyIdentifiers: true, MinifyWhitespace: true, Target: api.ES2018,
		})
		if len(result.Errors) > 0 {
			return buildError(result.Errors)
		}
		js = result.Code
	}
	// Server-rendered HTML needs styles before hydration, including static
	// exports that never run JS. Client-only pages and SPAs use one script.
	if _, ssr := s.webWrapper.(*webwrap.ReactHydrate); ssr && !s.options.Standalone {
		path := filepath.Join(s.options.OutDir, s.bundleKey+".css")
		if len(css) > 0 {
			if err := os.WriteFile(path, css, 0644); err != nil {
				return err
			}
		} else if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	} else if len(css) > 0 {
		encoded, err := json.Marshal(string(css))
		if err != nil {
			return err
		}
		style := fmt.Sprintf(`document.head.appendChild(document.createElement("style")).textContent = %s;`+"\n", encoded)
		js = append([]byte(style), js...)
	}
	if err := os.WriteFile(s.outputPath(), js, 0644); err != nil {
		return err
	}
	if s.options.Mode == "production" {
		hash := sha256.New()
		hash.Write(js)
		hash.Write(css)
		s.contentHash = fmt.Sprintf("%x", hash.Sum(nil)[:8])
	}
	s.dependencies = deps
	return nil
}

// Each build has one entry, so its inputs are exactly the transitive files
// needed to rebuild this page, including CSS and imports through index files.
func bundleDependencies(meta, page, webDir, modules string) ([]string, error) {
	var result struct {
		Inputs map[string]struct{} `json:"inputs"`
	}
	if err := json.Unmarshal([]byte(meta), &result); err != nil {
		return nil, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	absolute := func(path string) string {
		if filepath.IsAbs(path) {
			return filepath.Clean(path)
		}
		return filepath.Join(cwd, path)
	}
	// esbuild reports inputs relative to the resolved working directory.
	// Filter by real path, then restore the project path used by fsnotify.
	realCwd := resolvedPath(cwd)
	root := absolute(webDir)
	realRoot := resolvedPath(root)
	entry := resolvedPath(absolute(page))
	if modules != "" {
		modules = resolvedPath(absolute(modules)) + string(filepath.Separator)
	}
	var inputs []string
	for name := range result.Inputs {
		path := sourcePath(name)
		if name == "<stdin>" || strings.Contains("/"+filepath.ToSlash(path), "/node_modules/") {
			continue
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(realCwd, path)
		}
		if path == entry || (modules != "" && strings.HasPrefix(path, modules)) {
			continue
		}
		if root != realRoot && strings.HasPrefix(path, realRoot+string(filepath.Separator)) {
			path = filepath.Join(root, path[len(realRoot):])
		}
		if !filepath.IsAbs(page) {
			path, err = filepath.Rel(cwd, path)
			if err != nil {
				return nil, err
			}
		}
		inputs = append(inputs, path)
	}
	sort.Strings(inputs)
	return inputs, nil
}

func resolvedPath(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	// The configured module directory need not exist.
	return path
}
