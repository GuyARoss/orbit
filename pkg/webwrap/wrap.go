// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package webwrap

import (
	"embed"
	"io/fs"
	"path"

	"github.com/GuyARoss/orbit/pkg/embedutils"
	"github.com/GuyARoss/orbit/pkg/experiments"
	"github.com/GuyARoss/orbit/pkg/jsparse"
)

// JSWebWrapper supplies the browser entry code and the matching Go renderer.
// The bundler imports the original default export as Page and supplies props.
type JSWebWrapper interface {
	ClientEntry(page jsparse.JSDocument, bundleKey string) (string, error)
	DoesSatisfyConstraints(jsparse.JSDocument) bool
	RequiredBodyDOMElements() []string
	HydrationFile() []embedutils.FileReader
	Stats() *WrapStats
	Version() string
	DocumentTag(string) string
}

type WrapStats struct {
	WebVersion string
	Bundler    string
}

type JSWebWrapperList []JSWebWrapper

func (j JSWebWrapperList) FindFirst(page jsparse.JSDocument) JSWebWrapper {
	for _, r := range j {
		if r.DoesSatisfyConstraints(page) {
			return r
		}
	}
	return nil
}

func NewActiveMap() JSWebWrapperList {
	var react JSWebWrapper = &ReactCSR{}
	if experiments.GlobalExperimentalFeatures.PreferSSR {
		react = &ReactHydrate{}
	}
	return JSWebWrapperList{react, &JavascriptWrap{}}
}

//go:embed embed/javascript.go embed/react_*.go embed/*.pb.go
var embedFiles embed.FS

type embedFileReader struct {
	fileName string
}

func (r *embedFileReader) Read() (fs.File, error) {
	return embedFiles.Open(path.Join("embed", r.fileName))
}
