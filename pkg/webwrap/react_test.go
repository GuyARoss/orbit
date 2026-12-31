// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package webwrap

import (
	"errors"
	"strings"
	"testing"

	"github.com/GuyARoss/orbit/pkg/jsparse/mock"
)

func TestApplyReact_Error(t *testing.T) {
	tt := []struct {
		doc *mock.MockJsDocument
		err error
	}{
		{mock.NewMockJSDocument("", "blah", "test"), ErrInvalidComponent},
		{mock.NewMockJSDocument("lowercaseThing", "jsx", "test"), ErrComponentExport},
	}

	r := &ReactCSR{}

	for i, d := range tt {
		_, err := r.ClientEntry(d.doc, "key")

		if !errors.Is(err, d.err) {
			t.Errorf("(%d) got incorrect error", i)
		}
	}
}

func TestApplyReact(t *testing.T) {
	r := &ReactCSR{}

	p, err := r.ClientEntry(mock.NewMockJSDocument("Thing", "jsx", "test"), "key")
	if err != nil {
		t.Error("should not expect error during valid jsx parsing")
	}

	if !strings.Contains(p, "key_react_frame") || !strings.Contains(p, "ReactDOM.render") {
		t.Errorf("unexpected React entry %s", p)
	}
}
