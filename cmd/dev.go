// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package cmd

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GuyARoss/orbit/internal"
	"github.com/GuyARoss/orbit/pkg/experiments"
	"github.com/GuyARoss/orbit/pkg/hotreload"
	"github.com/GuyARoss/orbit/pkg/jsparse"
	"github.com/GuyARoss/orbit/pkg/log"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var devCMD = &cobra.Command{
	Use:          "dev",
	Short:        "Watch frontend files and reload the browser during development",
	Long:         "Bundle pages and generate the Go package on changes. Pass --app_entry to also build, run and restart your Go app.",
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		logger := log.NewDefaultLogger()

		err := experiments.Load(logger, viper.GetStringSlice("experimental"))
		if err != nil {
			logger.Warn(err.Error())
		}

		opts := internal.NewBuildOptsFromViper()
		opts.Mode = "development"
		ctx, cancel := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer cancel()
		devSession, err := internal.NewDevSession(ctx, &internal.SessionOpts{
			BuildOpts:     opts,
			HotReloadPort: viper.GetInt("hotreloadport"),
		})

		if err != nil {
			return err
		}

		defer devSession.Close()

		reloader := hotreload.New()
		timeout := time.Duration(viper.GetInt("timeout")) * time.Millisecond

		fileChangeOpts := &internal.ChangeRequestOpts{
			SafeFileTimeout: time.Duration(viper.GetInt("samefiletimeout")) * time.Millisecond,
			Parser:          &jsparse.JSFileParser{MetadataOnly: true},
		}

		devServer := internal.NewDevServer(reloader, logger, devSession, fileChangeOpts)

		return devServer.Run(ctx, timeout, viper.GetString("app_entry"))
	},
}

func init() {
	devCMD.PersistentFlags().String("app_entry", "", "Go file or main package to build, run and restart, e.g. main.go, . or ./cmd/server")
	viper.BindPFlag("app_entry", devCMD.PersistentFlags().Lookup("app_entry"))

	devCMD.PersistentFlags().Int("timeout", 500, "specifies the timeout duration in milliseconds until a change will be detected")
	viper.BindPFlag("timeout", devCMD.PersistentFlags().Lookup("timeout"))

	devCMD.PersistentFlags().Int("same_file_timeout", 500, "specifies the timeout duration in milliseconds until a change will be detected for repeating files")
	viper.BindPFlag("samefiletimeout", devCMD.PersistentFlags().Lookup("same_file_timeout"))

	devCMD.PersistentFlags().Int("hot_reload_port", 3005, "port used for hotreload")
	viper.BindPFlag("hotreloadport", devCMD.PersistentFlags().Lookup("hot_reload_port"))
}
