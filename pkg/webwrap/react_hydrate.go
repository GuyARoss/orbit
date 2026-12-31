// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package webwrap

import (
	"github.com/GuyARoss/orbit/pkg/embedutils"
	"github.com/GuyARoss/orbit/pkg/jsparse"
)

type ReactHydrate struct{ ReactCSR }

func (*ReactHydrate) ClientEntry(page jsparse.JSDocument, key string) (string, error) {
	return reactEntry(page, key, "hydrate")
}

func (*ReactHydrate) Version() string { return "reactHydrate" }

func (*ReactHydrate) Stats() *WrapStats {
	return &WrapStats{WebVersion: "React Hydrate", Bundler: "esbuild"}
}

func (*ReactHydrate) HydrationFile() []embedutils.FileReader {
	return []embedutils.FileReader{
		&embedFileReader{fileName: "react_hydrate.go"},
		&embedFileReader{fileName: "react_ssr.go"},
		&embedFileReader{fileName: "com.pb.go"},
		&embedFileReader{fileName: "com_grpc.pb.go"},
	}
}
