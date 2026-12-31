package orbitgen

import (
	"context"
	"fmt"
)
func javascript(ctx context.Context, bundleKey string, data []byte, doc *htmlDoc) (*htmlDoc, context.Context) {
	if v := ctx.Value(OrbitManifest); v == nil {
		doc.Head = append(doc.Head, fmt.Sprintf(`<script id="orbit_manifest" type="application/json">%s</script>`, data))
		ctx = context.WithValue(ctx, OrbitManifest, true)
	}
	doc.Body = append(doc.Body, fmt.Sprintf(`<script class="orbit_bk" src="/p/%s.js%s"></script>`, bundleKey, scriptVersion[bundleKey]))
	return doc, ctx
}
func reactCSR(ctx context.Context, bundleKey string, data []byte, doc *htmlDoc) (*htmlDoc, context.Context) {
	if v := ctx.Value(OrbitManifest); v == nil {
		doc.Head = append(doc.Head, fmt.Sprintf(`<script id="orbit_manifest" type="application/json">%s</script>`, data))
		ctx = context.WithValue(ctx, OrbitManifest, true)
	}
	doc.Body = append(doc.Body, fmt.Sprintf(`<script class="orbit_bk" src="/p/%s.js%s"></script>`, bundleKey, scriptVersion[bundleKey]))
	// The mount point must precede the script that renders into it.
	frame := fmt.Sprintf(`<div id="%s_react_frame"></div>`, bundleKey)
	doc.Body = append([]string{frame}, doc.Body...)
	return doc, ctx
}
var staticResourceMap = map[PageRender]bool{
	ThingPage: false,
	StaticPage: false,
	NamePage: false,
	AgePage: false,
}
var serverStartupTasks = []func(){}
type RenderFunction func(context.Context, string, []byte, *htmlDoc) (*htmlDoc, context.Context)
var wrapDocRender = map[PageRender]*DocumentRenderer{
	ThingPage: {fn: reactCSR, version: "reactCSR"},
	StaticPage: {fn: javascript, version: "javascript"},
	NamePage: {fn: reactCSR, version: "reactCSR"},
	AgePage: {fn: javascript, version: "javascript"},
}

type DocumentRenderer struct {
	fn RenderFunction
	version string
}
var bundleDir string = ".orbit/dist"

var publicDir string = "./public/index.html"
var hotReloadPort int = 0
type PageRender string

const ( 
	// orbit:page .//pages/thing.jsx
	ThingPage PageRender = "79e586fbcad45ddab385257f9f3d3eaf"
	// orbit:page .//pages/static.js
	StaticPage PageRender = "a33d65b63e235f0788c046da83f123c2"
	// orbit:page .//pages/name.jsx
	NamePage PageRender = "d3204a628de15bc7929ef30743f5ff2a"
	// orbit:page .//pages/age.js
	AgePage PageRender = "752668a8ac895cdea34ec499148eaa8b"
)

var scriptVersion = map[string]string{
	"79e586fbcad45ddab385257f9f3d3eaf": "?v=b058e6df6954a53c",
	"a33d65b63e235f0788c046da83f123c2": "?v=782240e90ff8a517",
	"d3204a628de15bc7929ef30743f5ff2a": "?v=f64c53d6303cd6bc",
	"752668a8ac895cdea34ec499148eaa8b": "?v=5498fe38e931687a",
}

var pageDependencies = map[PageRender][]string{
	ThingPage: {},
	StaticPage: {`<script>const onLoadTasks = []; window.addEventListener("load", () => onLoadTasks.forEach(task => task()))</script>`,
},
	NamePage: {},
	AgePage: {`<script>const onLoadTasks = []; window.addEventListener("load", () => onLoadTasks.forEach(task => task()))</script>`,
},
}

	
type HydrationCtxKey string

const (
	OrbitManifest HydrationCtxKey = "orbitManifest"
)

type BundleMode int32

const (
	DevBundleMode  BundleMode = 0
	ProdBundleMode BundleMode = 1
)

var CurrentDevMode BundleMode = ProdBundleMode
var routeTable = map[PageRender]string{
}