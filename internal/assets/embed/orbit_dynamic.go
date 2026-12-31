package orbit

import "context"

// Stand-ins for declarations generated in orb_env.go when testing orbit.go.

var bundleDir string = ".orbit/dist"

var staticResourceMap = map[PageRender]bool{}

var pageDependencies = map[PageRender][]string{}

type PageRender string

var publicDir string = "./public/index.html"

type BundleMode int32

const (
	DevBundleMode  BundleMode = 0
	ProdBundleMode BundleMode = 1
)

var CurrentDevMode BundleMode

var hotReloadPort = 1000

var serverStartupTasks = []func(){}

type DocumentRenderer struct {
	fn      func(context.Context, string, []byte, *htmlDoc) (*htmlDoc, context.Context)
	version string
}

var wrapDocRender = map[PageRender]*DocumentRenderer{}

var routeTable = map[PageRender]string{}
