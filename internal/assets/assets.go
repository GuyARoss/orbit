// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package assets

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed embed/orbit.go embed/orbit_test.go embed/hotreload.js embed/com.proto
var content embed.FS

type File string

const (
	HotReload      File = "hotreload.js"
	Tests          File = "orbit_test.go"
	PrimaryPackage File = "orbit.go"
	SSRProtoFile   File = "com.proto"
)

func (f File) Read() (fs.File, error) {
	return content.Open("embed/" + string(f))
}

func (f File) WriteTo(dir string) error {
	data, err := content.ReadFile("embed/" + string(f))
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, string(f)), data, 0644)
}
