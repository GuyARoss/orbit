// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package srcpack

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/GuyARoss/orbit/pkg/jsparse"
	"github.com/GuyARoss/orbit/pkg/log"
	"github.com/GuyARoss/orbit/pkg/webwrap"
)

// CachedEnvKeys represents a map where the key is the filepath
// for the env setting and where the value is a bundler key
type CachedEnvKeys map[string]string

// packer is the primary struct used for packing a directory of javascript files into
// valid web components.
type JSPacker struct {
	JsParser         jsparse.JSParser
	ValidWebWrappers webwrap.JSWebWrapperList
	BundleOptions    BundleOptions
	WebDir           string
	cachedBundleKeys CachedEnvKeys
}

// PackMany builds independent browser scripts concurrently. Wait for the
// entire build before generating a shared server entry or publishing metadata.
func (p *JSPacker) PackMany(pages []string, logger log.Logger) (PackedComponentList, error) {
	components := make(PackedComponentList, len(pages))
	var wg sync.WaitGroup
	var mu sync.Mutex
	var packErr error
	for i, path := range pages {
		wg.Add(1)
		go func(i int, path string) {
			defer wg.Done()
			start := time.Now()
			component, err := p.PackSingle(path)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if packErr == nil {
					packErr = fmt.Errorf("%s: %w", path, err)
				}
				return
			}
			components[i] = component
			if logger != nil {
				stats := component.WebWrapper().Stats()
				logger.Info(fmt.Sprintf("%s - %s", path, time.Since(start).Round(time.Millisecond)))
				logger.Info(fmt.Sprintf("[web: %s, bundler: %s]\n", stats.WebVersion, stats.Bundler))
			}
		}(i, path)
	}
	wg.Wait()
	if packErr == nil {
		packErr = BuildServer(components, p.BundleOptions)
	}
	if packErr != nil {
		components.Dispose()
		return nil, packErr
	}
	return components, nil
}

func (p *JSPacker) PackSingle(file string) (PackComponent, error) {
	return NewComponent(context.TODO(), &NewComponentOpts{
		DefaultKey:    p.cachedBundleKeys[file],
		FilePath:      file,
		WebDir:        p.WebDir,
		JSWebWrappers: p.ValidWebWrappers,
		JSParser:      p.JsParser,
		BundleOptions: p.BundleOptions,
	})
}

type PackedComponentList []PackComponent

func (l PackedComponentList) Dispose() {
	for _, c := range l {
		if c != nil {
			c.Dispose()
		}
	}
}

// Write creates an audit file of all the current components to the specified file
func (l PackedComponentList) Write(path string) error {
	var out strings.Builder
	out.WriteString("audit: components\n")
	for _, c := range l {
		fmt.Fprintf(&out, "%s %s\n", c.Name(), c.BundleKey())
	}
	return os.WriteFile(path, []byte(out.String()), 0644)
}

func NewDefaultPacker(webDir string, keys CachedEnvKeys, options BundleOptions) *JSPacker {
	return &JSPacker{
		JsParser:         &jsparse.JSFileParser{MetadataOnly: true},
		ValidWebWrappers: webwrap.NewActiveMap(),
		BundleOptions:    options,
		WebDir:           webDir,
		cachedBundleKeys: keys,
	}
}
