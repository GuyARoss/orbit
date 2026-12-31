// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package internal

import (
	"errors"
	"fmt"
	"os"

	"github.com/GuyARoss/orbit/internal/srcpack"
	"github.com/GuyARoss/orbit/pkg/fsutils"
	"github.com/GuyARoss/orbit/pkg/htmlparse"
)

// SPABuildOpts options used to build a SPA (single-page-application)
type SPABuildOpts struct {
	// PublicHTMLPath is the html path that if set gets used as a base for the
	// output of the web application.
	PublicHTMLPath string
	// SpaOutDir is the directory that the spa will get built to
	SpaOutDir string
}

var ErrWrapperNotFound = errors.New("instance of web wrapper was not initialized to the component")

func BuildSPA(component srcpack.PackComponent, opts *SPABuildOpts) error {
	// this bundle component should get copied from the .orbit/dist to the spa_output
	bundlePath := fmt.Sprintf(".orbit/dist/%s.js", component.BundleKey())
	outDir := opts.SpaOutDir

	if _, err := os.Stat(outDir); os.IsNotExist(err) {
		if err := os.Mkdir(outDir, os.ModePerm); err != nil {
			return fmt.Errorf("cannot setup spa out directory %s", err)
		}
	}

	if err := fsutils.CopyFile(bundlePath, fmt.Sprintf("%s/%s.js", outDir, component.BundleKey())); err != nil {
		return fmt.Errorf("cannot copy file %s", err)
	}

	// parse the html page (if exists) and add the javascript to it.
	htmlDoc := htmlparse.NewEmptyDoc()

	if opts.PublicHTMLPath != "" {
		// if a public html path is found, we use the contents as a base
		htmlDoc = htmlparse.DocFromFile(opts.PublicHTMLPath)
	}

	wr := component.WebWrapper()
	if wr == nil {
		return ErrWrapperNotFound
	}

	body := wr.RequiredBodyDOMElements()
	// note: altering the order of the appends will break functionality
	htmlDoc.Body = append(htmlDoc.Body, wr.DocumentTag(component.BundleKey()))

	htmlDoc.Body = append(htmlDoc.Body, body...)
	htmlDoc.Body = append(htmlDoc.Body, fmt.Sprintf(`<script src="./%s.js"></script>`, component.BundleKey()))

	return htmlDoc.SaveToFile(fmt.Sprintf("%s/index.html", outDir))
}
