// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package cmd

import (
	"fmt"

	"github.com/GuyARoss/orbit/internal"
	"github.com/GuyARoss/orbit/pkg/experiments"
	"github.com/GuyARoss/orbit/pkg/log"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var buildCMD = &cobra.Command{
	Use:          "build",
	Long:         "bundle data given the specified pages in prod mode",
	Short:        "bundle data given the specified pages in prod mode",
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		logger := log.NewDefaultLogger()

		err := experiments.Load(logger, viper.GetStringSlice("experimental"))
		if err != nil {
			logger.Warn(err.Error())
		}

		buildOpts := internal.NewBuildOptsFromViper()
		if buildOpts.Mode != "production" {
			logger.Warn(fmt.Sprintf("bundling mode '%s'\n", buildOpts.Mode))
		}

		components, err := internal.Build(buildOpts)
		if err != nil {
			return err
		}
		if len(components) == 0 {
			logger.Warn("no components were found, exiting")
			return nil
		}
		if buildOpts.PriorityEntry != "" {
			if err := internal.BuildSPA(components[0], &internal.SPABuildOpts{
				PublicHTMLPath: buildOpts.PublicPath,
				SpaOutDir:      viper.GetString("spa_out_dir"),
			}); err != nil {
				return err
			}
		}
		if path := viper.GetString("audit_path"); path != "" {
			if err := components.Write(path); err != nil {
				return err
			}
		}
		if path := viper.GetString("dep_map_out_dir"); path != "" {
			return components.SourceMap().Write(path)
		}
		return nil
	},
}

func init() {
	var pageaudit string
	var mode string

	buildCMD.PersistentFlags().StringVar(&pageaudit, "audit_path", "", "file path used to output an audit file for the pages")
	viper.BindPFlag("audit_path", buildCMD.PersistentFlags().Lookup("audit_path"))

	buildCMD.PersistentFlags().StringVar(&mode, "mode", "production", "specifies the underlying bundler mode to run in")
	viper.BindPFlag("mode", buildCMD.PersistentFlags().Lookup("mode"))
}
