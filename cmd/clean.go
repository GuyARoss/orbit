// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package cmd

import (
	"github.com/GuyARoss/orbit/internal"
	"github.com/GuyARoss/orbit/pkg/log"
	"github.com/spf13/cobra"
)

var cleanCMD = &cobra.Command{
	Use:   "clean",
	Short: "clean",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := (&internal.FileStructure{}).Cleanup(); err != nil {
			return err
		}
		log.NewDefaultLogger().Info("paths cleaned")
		return nil
	},
}
