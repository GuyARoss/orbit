// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package mock

import (
	"errors"

	"github.com/GuyARoss/orbit/pkg/embedutils"
	"github.com/GuyARoss/orbit/pkg/jsparse"
	"github.com/GuyARoss/orbit/pkg/webwrap"
)

type MockWrapper struct {
	Satisfy    bool
	FailBundle bool
}

func (m *MockWrapper) DocumentTag(string) string { return "" }

func (m *MockWrapper) ClientEntry(jsparse.JSDocument, string) (string, error) {
	if m.FailBundle {
		return "", errors.New("fail")
	}
	return "", nil
}

func (m *MockWrapper) DoesSatisfyConstraints(doc jsparse.JSDocument) bool { return m.Satisfy }
func (m *MockWrapper) Version() string                                    { return "" }
func (m *MockWrapper) RequiredBodyDOMElements() []string {
	return nil
}

func (m *MockWrapper) Stats() *webwrap.WrapStats {
	return &webwrap.WrapStats{}
}

func (b *MockWrapper) HydrationFile() []embedutils.FileReader {
	return nil
}
