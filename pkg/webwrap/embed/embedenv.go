package webwrap

import "github.com/GuyARoss/orbit/pkg/htmlparse"

// Stand-ins for the types and variables supplied by generated Go packages.
type htmlDoc = htmlparse.HTMLDoc

func DocFromFile(path string) *htmlDoc {
	return htmlparse.DocFromFile(path)
}

func setupDoc() *htmlDoc { return &htmlDoc{} }

var bundleDir string = ".orbit/dist"

var staticResourceMap map[PageRender]bool

var scriptVersion map[string]string

var pageDependencies map[PageRender][]string

var serverStartupTasks = []func(){}

type PageRender string

// Static generation needs only the page keys. The generated package supplies
// the actual renderer functions when serving HTTP requests.
type DocumentRenderer struct{}

func NewEmptyDocumentRenderer(string) *DocumentRenderer {
	return &DocumentRenderer{}
}

var wrapDocRender = map[PageRender]*DocumentRenderer{}

type HydrationCtxKey string

const (
	OrbitManifest HydrationCtxKey = "orbitManifest"
)
