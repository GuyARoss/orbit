// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package cmd

import (
	"log"
	"os/exec"
	"path/filepath"

	"github.com/GuyARoss/orbit/internal"
	"github.com/GuyARoss/orbit/pkg/prompt"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var initCMD = &cobra.Command{
	Use:  "init",
	Long: "initializes the project directory",
	Run: func(cmd *cobra.Command, args []string) {
		out := viper.GetString("out_dir")
		nodeDependencies := map[string]string{
			"react":            "^16.14.0",
			"react-dom":        "^16.14.0",
			"react-router-dom": "^5.2.0",
		}
		for _, feature := range viper.GetStringSlice("experimental") {
			if feature == "ssr" {
				nodeDependencies["@grpc/grpc-js"] = "^1.8.4"
				nodeDependencies["@grpc/proto-loader"] = "^0.7.0"
			}
		}

		pkgJson := &internal.PackageJSONTemplate{
			Name:         prompt.StringPrompt("Project Name: "),
			Version:      prompt.StringPrompt("Project Version: "),
			Description:  prompt.StringPrompt("Project Description: "),
			Author:       prompt.StringPrompt("Author: "),
			License:      prompt.StringPrompt("License: "),
			Dependencies: nodeDependencies,
		}

		err := pkgJson.Write(filepath.Join(out, "package.json"))
		if err != nil {
			log.Fatal(err)
		}

		execcmd := exec.Command("npm", "install")
		execcmd.Dir = out
		if err := execcmd.Run(); err != nil {
			log.Fatal(err)
		}

		err = (&internal.FileStructure{
			PackageName: viper.GetString("package_name"),
			OutDir:      out,
		}).Make()

		if err != nil {
			log.Fatal(err)
		}
	},
}
