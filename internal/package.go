// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package internal

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/GuyARoss/orbit/internal/assets"
	"github.com/GuyARoss/orbit/internal/srcpack"
)

// PackageJSONTemplate struct for nodejs package.json file.
type PackageJSONTemplate struct {
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	Author       string            `json:"author"`
	License      string            `json:"license"`
	Description  string            `json:"description"`
	Dependencies map[string]string `json:"dependencies"`
}

// Write creates a new package.json to the provided path
func (p *PackageJSONTemplate) Write(path string) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// FileStructure describes the directories and runtime assets for a build.
type FileStructure struct {
	PackageName string
	OutDir      string
	HotReload   bool
	Mkdirs      []string
}

func (s *FileStructure) Cleanup() error {
	for _, dir := range append([]string{".orbit"}, s.Mkdirs...) {
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
	}
	return nil
}

func (s *FileStructure) Make() error {
	for _, dir := range s.Mkdirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	if s.PackageName != "" {
		if err := os.Mkdir(filepath.Join(s.OutDir, s.PackageName), 0755); err != nil && !os.IsExist(err) {
			return err
		}
	}
	for _, dir := range []string{".orbit/base/pages", ".orbit/dist", ".orbit/assets"} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	if err := assets.SSRProtoFile.WriteTo(".orbit/assets"); err != nil {
		return err
	}
	if s.HotReload {
		return assets.HotReload.WriteTo(".orbit/dist")
	}
	return nil
}

// CachedEnvFromFile reads the page comments and their following Go constants.
func CachedEnvFromFile(path string) (srcpack.CachedEnvKeys, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	keys := make(srcpack.CachedEnvKeys)
	scanner := bufio.NewScanner(file)
	var page string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "// orbit:page ") {
			page = strings.TrimPrefix(line, "// orbit:page ")
			continue
		}
		if page != "" {
			if _, key, ok := strings.Cut(line, " PageRender = "); ok {
				keys[page] = strings.Trim(key, `"`)
			}
			page = ""
		}
	}
	return keys, scanner.Err()
}
