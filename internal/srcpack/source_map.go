// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package srcpack

import (
	"path/filepath"

	dependtree "github.com/GuyARoss/orbit/pkg/depend_tree"
)

// SourceMap reverses esbuild's per-page input lists for the development
// watcher and --dep_map_out_dir. No second parse or recursive walk is needed.
func (pages PackedComponentList) SourceMap() dependtree.DependencySourceMap {
	m := make(dependtree.DependencySourceMap)
	for _, page := range pages {
		root := filepath.Clean(page.OriginalFilePath())
		for _, input := range page.Dependencies() {
			m[input] = append(m[input], root)
		}
	}
	return m
}
