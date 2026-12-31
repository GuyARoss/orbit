package orbitgen

import (
	"context"
	"fmt"
)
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
	ExampleTwoPage: false,
	ExamplePage: false,
}
var serverStartupTasks = []func(){}
type RenderFunction func(context.Context, string, []byte, *htmlDoc) (*htmlDoc, context.Context)
var wrapDocRender = map[PageRender]*DocumentRenderer{
	ExampleTwoPage: {fn: reactCSR, version: "reactCSR"},
	ExamplePage: {fn: reactCSR, version: "reactCSR"},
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
	// orbit:page .//pages/example2.jsx
	ExampleTwoPage PageRender = "fe9faa2750e8559c8c213c2c25c4ce73"
	// orbit:page .//pages/example.jsx
	ExamplePage PageRender = "496a05464c3f5aa89e1d8bed7afe59d4"
)

var scriptVersion = map[string]string{
	"fe9faa2750e8559c8c213c2c25c4ce73": "?v=a8d571706be367d1",
	"496a05464c3f5aa89e1d8bed7afe59d4": "?v=ec79b1512f9dc6c4",
}

var pageDependencies = map[PageRender][]string{
	ExampleTwoPage: {},
	ExamplePage: {},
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
	ExampleTwoPage: "/second",
}