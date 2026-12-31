// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package webwrap

import (
	"github.com/GuyARoss/orbit/pkg/embedutils"
	"github.com/GuyARoss/orbit/pkg/jsparse"
)

type JavascriptWrap struct{}

func (*JavascriptWrap) DocumentTag(string) string { return "" }

func (*JavascriptWrap) ClientEntry(jsparse.JSDocument, string) (string, error) {
	return `onLoadTasks.push(() => Page(props))`, nil
}

func (*JavascriptWrap) DoesSatisfyConstraints(page jsparse.JSDocument) bool {
	return page.Extension() == "js" || page.Extension() == "ts"
}

func (*JavascriptWrap) Version() string { return "javascript" }

func (*JavascriptWrap) Stats() *WrapStats {
	return &WrapStats{WebVersion: "javascript", Bundler: "esbuild"}
}

func (*JavascriptWrap) RequiredBodyDOMElements() []string {
	return []string{`<script>const onLoadTasks = []; window.addEventListener("load", () => onLoadTasks.forEach(task => task()))</script>`}
}

func (*JavascriptWrap) HydrationFile() []embedutils.FileReader {
	return []embedutils.FileReader{&embedFileReader{fileName: "javascript.go"}}
}
