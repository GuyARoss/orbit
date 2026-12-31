// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package srcpack

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GuyARoss/orbit/pkg/jsparse"
	"github.com/GuyARoss/orbit/pkg/webwrap"
)

func writeSource(t *testing.T, dir, name, source string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func readScript(t *testing.T, dir, key string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, key+".js"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestBrowserBundle(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	root, out := t.TempDir(), t.TempDir()
	// Local stand-ins keep the Go tests independent of npm and the network.
	modules := filepath.Join(root, "packages")
	writeSource(t, modules, "react/jsx-runtime.js", "export const jsx = (tag, props) => ({tag, props})")
	writeSource(t, modules, "react-dom/index.js", "export default { render: (value, target) => target.render(value) }")
	path := writeSource(t, root, "pages/view.tsx", `// orbit:route /view
import styles from "./view.css"
import content from "./body.html"
const View = ({ title }: {title: string}) => <h1 className={styles.title}>{title + content}</h1>
export default View`)
	writeSource(t, root, "pages/view.css", ".title { color: red }")
	writeSource(t, root, "pages/body.html", "<b>local content</b>")
	component, err := NewComponent(context.Background(), &NewComponentOpts{
		FilePath: path, WebDir: root, DefaultKey: "cached",
		JSParser: &jsparse.JSFileParser{}, JSWebWrappers: webwrap.NewActiveMap(),
		BundleOptions: BundleOptions{Mode: "production", NodeModuleDir: modules, OutDir: out},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer component.Dispose()
	if component.JsDocument().OrbitRoutePath() != "/view" || component.IsStaticResource() {
		t.Fatal("page metadata was lost")
	}
	if component.ContentHash() == "" {
		t.Fatal("production bundle has no cache version")
	}
	code := string(readScript(t, out, "cached"))
	for _, want := range []string{"cached_react_frame", "orbit_manifest", "local content", "color:red", "createElement"} {
		if !strings.Contains(code, want) {
			t.Errorf("missing %q in bundle", want)
		}
	}
	if deps := component.Dependencies(); len(deps) != 2 {
		t.Fatalf("expected only the local CSS and HTML inputs, got %v", deps)
	}
}

func TestSymlinkedProjectDependencies(t *testing.T) {
	// macOS exposes its temporary directory through /var -> /private/var.
	// The watcher sees the original path even when esbuild resolves the link.
	root := filepath.Join(t.TempDir(), "project")
	if err := os.Symlink(t.TempDir(), root); err != nil {
		t.Skipf("cannot create a directory symlink: %v", err)
	}
	modules := filepath.Join(root, "packages")
	writeSource(t, modules, "library/index.js", "export default 'library'")
	entry := writeSource(t, root, "pages/home.js", `import message from "../message"
import library from "library"
import "./home.css"
const Home = () => console.log(message, library)
export default Home`)
	message := writeSource(t, root, "message.js", "export default 'hello'")
	sheet := writeSource(t, root, "pages/home.css", "body { color: red }")

	packer := NewDefaultPacker(root, nil, BundleOptions{
		Mode: "development", OutDir: t.TempDir(), NodeModuleDir: modules, Incremental: true,
	})
	page, err := packer.PackSingle(entry)
	if err != nil {
		t.Fatal(err)
	}
	defer page.Dispose()
	inputs := PackedComponentList{page}.SourceMap()
	if len(inputs) != 2 {
		t.Fatalf("expected only local imports, got %v", inputs)
	}
	for _, path := range []string{message, sheet} {
		if pages := inputs.FindRoot(path); len(pages) != 1 || pages[0] != entry {
			t.Errorf("watcher lost import %s: %v", path, inputs)
		}
	}
}

func TestIncrementalBundle(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir, out := t.TempDir(), t.TempDir()
	path := writeSource(t, dir, "pages/home.js", `import message from "../components"
const home = ({ name }) => console.log(message, name, process.env.NODE_ENV)
export default home`)
	writeSource(t, dir, "components/index.ts", "export { default } from './text'")
	writeSource(t, dir, "components/text.ts", "const text: string = 'first text'; export default text")
	component, err := NewComponent(context.Background(), &NewComponentOpts{
		FilePath: path, WebDir: dir, JSParser: &jsparse.JSFileParser{},
		JSWebWrappers: webwrap.NewActiveMap(),
		BundleOptions: BundleOptions{Mode: "development", OutDir: out, Incremental: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer component.Dispose()
	key := component.BundleKey()
	if component.ContentHash() != "" {
		t.Fatal("dev scripts should have stable URLs")
	}
	initial := readScript(t, out, key)
	for _, want := range []string{"first text", "development", "onLoadTasks", "orbit_manifest"} {
		if !bytes.Contains(initial, []byte(want)) {
			t.Errorf("missing %q in output", want)
		}
	}
	pages := PackedComponentList{component}
	if len(pages.SourceMap()) != 2 || len(pages.SourceMap()[filepath.Join(dir, "components/text.ts")]) != 1 {
		t.Fatalf("expected both direct and transitive imports, got %v", pages.SourceMap())
	}
	writeSource(t, dir, "components/index.ts", "export default (")
	if err := component.Repack(); err == nil || !strings.Contains(err.Error(), "index.ts") {
		t.Fatalf("expected a diagnostic for the imported file, got %v", err)
	}
	if !bytes.Equal(initial, readScript(t, out, key)) {
		t.Fatal("failed rebuild overwrote the working bundle")
	}
	writeSource(t, dir, "components/index.ts", "export default 'updated text'")
	if err := component.Repack(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(readScript(t, out, key), []byte("updated text")) || len(pages.SourceMap()) != 1 {
		t.Fatalf("expected updated output and dependencies, got %v", pages.SourceMap())
	}
}
