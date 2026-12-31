// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package webwrap

import (
	"errors"
	"fmt"
	"unicode"
	"unicode/utf8"

	"github.com/GuyARoss/orbit/pkg/embedutils"
	"github.com/GuyARoss/orbit/pkg/jsparse"
)

type ReactCSR struct{}

var ErrComponentExport = errors.New("prefer capitalization for jsx components")
var ErrInvalidComponent = errors.New("invalid jsx component")

func (*ReactCSR) DocumentTag(key string) string {
	return fmt.Sprintf(`<div id="%s_react_frame"></div>`, key)
}

func reactEntry(page jsparse.JSDocument, key, method string) (string, error) {
	if page.Name() == "" {
		return "", ErrInvalidComponent
	}
	if first, _ := utf8.DecodeRuneInString(page.Name()); !unicode.IsUpper(first) {
		return "", ErrComponentExport
	}
	return fmt.Sprintf(`import ReactDOM from "react-dom"
ReactDOM.%s(<Page {...props} />, document.getElementById(%q))`, method, key+"_react_frame"), nil
}

func (*ReactCSR) ClientEntry(page jsparse.JSDocument, key string) (string, error) {
	return reactEntry(page, key, "render")
}

func (*ReactCSR) Version() string { return "reactCSR" }

func (*ReactCSR) Stats() *WrapStats {
	return &WrapStats{WebVersion: "React CSR", Bundler: "esbuild"}
}

func (*ReactCSR) RequiredBodyDOMElements() []string { return nil }

func (*ReactCSR) HydrationFile() []embedutils.FileReader {
	return []embedutils.FileReader{&embedFileReader{fileName: "react_csr.go"}}
}

func (*ReactCSR) DoesSatisfyConstraints(page jsparse.JSDocument) bool {
	return (page.Extension() == "jsx" || page.Extension() == "tsx") && page.DefaultExport() != nil
}
