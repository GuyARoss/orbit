// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package libout

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/GuyARoss/orbit/pkg/embedutils"
)

// GOLibFile is one generated Go source file.
type GOLibFile struct {
	PackageName string
	Body        string
}

// Avoid spurious Go restarts when only one generated file changes.
func (l *GOLibFile) Write(path string) error {
	source := "package " + l.PackageName + "\n\n" + l.Body
	if old, err := os.ReadFile(path); err == nil && string(old) == source {
		return nil
	}
	return os.WriteFile(path, []byte(source), 0644)
}

type parsedGoFile struct {
	Body    string
	Imports []string
}

func (g *parsedGoFile) Serialize() string {
	s := strings.Builder{}

	s.WriteString("import (\n")
	exist := make(map[string]bool)
	for _, im := range g.Imports {
		if exist[im] {
			continue
		}

		fmt.Fprintf(&s, "\t%q\n", im)
		exist[im] = true
	}
	s.WriteString(")\n")
	s.WriteString(g.Body)

	return s.String()
}

type goParser struct {
	contextOfImport bool
	imports         []string
}

func (p *goParser) parseLine(line string) string {
	trimmed := strings.TrimSpace(line)
	switch {
	case strings.HasPrefix(trimmed, "package "):
		return ""
	case trimmed == "import (":
		p.contextOfImport = true
		return ""
	case p.contextOfImport && trimmed == ")":
		p.contextOfImport = false
		return ""
	case p.contextOfImport || strings.HasPrefix(trimmed, "import "):
		if _, rest, ok := strings.Cut(trimmed, `"`); ok {
			if name, _, ok := strings.Cut(rest, `"`); ok {
				p.imports = append(p.imports, name)
			}
		}
		return ""
	default:
		return line
	}
}

func parseFile(entry embedutils.FileReader) (*parsedGoFile, error) {
	file, err := entry.Read()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var p goParser
	var out strings.Builder
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if line := p.parseLine(scanner.Text()); line != "" {
			out.WriteString(line)
			out.WriteByte('\n')
		}
	}
	return &parsedGoFile{Imports: p.imports, Body: out.String()}, scanner.Err()
}

func (bg *BundleGroup) envFile() (*GOLibFile, error) {
	var out strings.Builder
	b := parsedGoFile{Imports: []string{"context"}}

	// Collect each renderer once, in a stable order.
	versions := make([]string, 0, len(bg.wrapDocRender))
	for version := range bg.wrapDocRender {
		versions = append(versions, version)
	}
	sort.Strings(versions)
	for _, version := range versions {
		for _, f := range bg.wrapDocRender[version] {
			str, err := parseFile(f)
			if err != nil {
				return nil, err
			}
			b.Imports = append(b.Imports, str.Imports...)
			b.Body += str.Body
		}
	}

	out.WriteString(b.Serialize())
	out.WriteString("var staticResourceMap = map[PageRender]bool{\n")

	for _, p := range bg.pages {
		fmt.Fprintf(&out, "\t%s: %t,\n", p.name, p.isStaticResource)
	}

	out.WriteString("}\n")

	out.WriteString("var serverStartupTasks = []func(){}\n")
	out.WriteString("type RenderFunction func(context.Context, string, []byte, *htmlDoc) (*htmlDoc, context.Context)\n")

	out.WriteString("var wrapDocRender = map[PageRender]*DocumentRenderer{\n")
	for _, p := range bg.pages {
		fmt.Fprintf(&out, "\t%s: {fn: %s, version: %q},\n", p.name, p.wrapVersion, p.wrapVersion)
	}
	out.WriteString("}\n")

	out.WriteString(`
type DocumentRenderer struct {
	fn RenderFunction
	version string
}`)

	fmt.Fprintf(&out, "\nvar bundleDir string = %q\n", bg.BaseBundleOut)
	fmt.Fprintf(&out, "\nvar publicDir string = %q\n", bg.PublicDir)
	fmt.Fprintf(&out, "var hotReloadPort int = %d\n", bg.HotReloadPort)

	out.WriteString("type PageRender string\n\n")
	if len(bg.pages) > 0 {
		out.WriteString("const ( \n")
		for _, p := range bg.pages {
			fmt.Fprintf(&out, "\t// orbit:page %s\n\t%s PageRender = %q\n", p.filePath, p.name, p.bundleKey)
		}
		out.WriteString(")\n")
	}

	// Page keys are stable across edits. Only production URLs need a cache
	// version because the generated file server sends immutable headers.
	out.WriteString("\nvar scriptVersion = map[string]string{\n")
	for _, p := range bg.pages {
		if p.contentHash != "" {
			fmt.Fprintf(&out, "\t%q: %q,\n", p.bundleKey, "?v="+p.contentHash)
		}
	}
	out.WriteString("}\n")
	out.WriteString("\nvar pageDependencies = map[PageRender][]string{\n")

	for _, p := range bg.pages {
		fmt.Fprintf(&out, "\t%s: {", p.name)
		for _, element := range bg.componentBodyMap[p.wrapVersion] {
			fmt.Fprintf(&out, "`%s`,\n", element)
		}
		out.WriteString("},\n")
	}
	out.WriteString("}\n")

	out.WriteString(`
	
type HydrationCtxKey string

const (
	OrbitManifest HydrationCtxKey = "orbitManifest"
)
`)

	out.WriteString(`
type BundleMode int32

const (
	DevBundleMode  BundleMode = 0
	ProdBundleMode BundleMode = 1
)

`)

	if bg.BundleMode == "production" {
		out.WriteString("var CurrentDevMode BundleMode = ProdBundleMode")
	} else {
		out.WriteString("var CurrentDevMode BundleMode = DevBundleMode")
	}

	out.WriteString("\nvar routeTable = map[PageRender]string{\n")
	for _, p := range bg.pages {
		if route, ok := bg.routeTable[p.name]; ok {
			fmt.Fprintf(&out, "\t%s: %q,\n", p.name, route)
		}
	}
	out.WriteString("}")

	return &GOLibFile{
		PackageName: bg.PackageName,
		Body:        out.String(),
	}, nil
}
