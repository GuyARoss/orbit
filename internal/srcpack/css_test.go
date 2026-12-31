// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package srcpack

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GuyARoss/orbit/pkg/jsparse"
	"github.com/GuyARoss/orbit/pkg/webwrap"
	"github.com/evanw/esbuild/pkg/api"
)

// Each browser entry is built independently. Node imports both pages in one
// bundle, and RenderPages can put both browser entries in the same document.
func TestCSSModuleScopes(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"left", "right"} {
		writeSource(t, root, dir+"/styles.css", ".heading { color: red }")
		writeSource(t, root, dir+"/entry.js", `import styles from "./styles.css"; console.log(styles.heading)`)
	}
	writeSource(t, root, "server.js", `import "./right/entry.js"; import "./left/entry.js"`)
	selector := regexp.MustCompile(`\.([\w-]+)\s*\{`)
	for _, mode := range []string{"production", "development"} {
		t.Run(mode, func(t *testing.T) {
			bundle := func(entry string, platform api.Platform) (js, css string) {
				t.Helper()
				opts := BundleOptions{Mode: mode}.buildOptions()
				opts.Platform = platform
				opts.EntryPoints = []string{filepath.Join(root, entry)}
				opts.Outfile = filepath.Join(root, "out.js")
				result := api.Build(opts)
				if len(result.Errors) > 0 {
					t.Fatal(buildError(result.Errors))
				}
				for _, file := range result.OutputFiles {
					switch filepath.Ext(file.Path) {
					case ".js":
						js = string(file.Contents)
					case ".css":
						css = string(file.Contents)
					}
				}
				return js, css
			}
			server, serverCSS := bundle("server.js", api.PlatformNode)
			seen := map[string]bool{}
			for _, dir := range []string{"left", "right"} {
				client, css := bundle(dir+"/entry.js", api.PlatformBrowser)
				match := selector.FindStringSubmatch(css)
				if match == nil {
					t.Fatalf("no class selector in %q", css)
				}
				name := match[1]
				if seen[name] {
					t.Fatalf("different stylesheets produced the same class %q", name)
				}
				seen[name] = true
				if !strings.Contains(client, name) || !strings.Contains(server, name) || !strings.Contains(serverCSS, "."+name) {
					t.Fatalf("class %q missing from a bundle: %s / %s / %s", name, client, server, serverCSS)
				}
			}
		})
	}
}

func TestSSRStylesheetRebuild(t *testing.T) {
	root, out := t.TempDir(), t.TempDir()
	writeSource(t, root, "node_modules/react/jsx-runtime.js", "export const jsx = (tag, props) => props")
	writeSource(t, root, "node_modules/react-dom/index.js", "export default {hydrate: console.log}")
	entry := writeSource(t, root, "view.jsx", `import styles from "./styles.css"
const View = () => <h1 className={styles.title} />
export default View`)
	sheet := writeSource(t, root, "styles.css", `@import "./theme.css"; .title { color: var(--color) }`)
	theme := writeSource(t, root, "theme.css", ":root { --color: red }")
	component, err := NewComponent(context.Background(), &NewComponentOpts{
		FilePath: entry, WebDir: root, DefaultKey: "view",
		JSParser: &jsparse.JSFileParser{}, JSWebWrappers: webwrap.JSWebWrapperList{&webwrap.ReactHydrate{}},
		BundleOptions: BundleOptions{Mode: "development", OutDir: out, Incremental: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer component.Dispose()
	inputs := PackedComponentList{component}.SourceMap()
	for _, path := range []string{sheet, theme} {
		if pages := inputs.FindRoot(path); len(pages) != 1 || pages[0] != entry {
			t.Fatalf("watcher lost stylesheet %s: %v", path, inputs)
		}
	}
	path := filepath.Join(out, "view.css")
	writeSource(t, root, "theme.css", ":root { --color: blue }")
	if err := component.Repack(); err != nil {
		t.Fatal(err)
	}
	if css, err := os.ReadFile(path); err != nil || !strings.Contains(string(css), "blue") {
		t.Fatalf("expected updated CSS, got %q, %v", css, err)
	}
	writeSource(t, root, "view.jsx", "const View = () => <h1 />; export default View")
	if err := component.Repack(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) || len(component.Dependencies()) != 0 {
		t.Fatal("removing the last import left a stale stylesheet or watcher dependency")
	}
}
