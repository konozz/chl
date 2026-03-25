package cmd

import (
	"github.com/spf13/cobra"
	"github.com/zyfy29/chl/config"
)

var modeCmd = &cobra.Command{
	Use:   "mode [chr|sbb|gyt]",
	Short: "Get or set current mode",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			cmd.Println(config.Conf.Reserved.Mode)
			return
		}

		mode := args[0]
		if !config.IsValidMode(mode) {
			cmd.PrintErrf("Invalid mode: %s. Valid values: %s, %s, %s\n", mode, config.ModeChr, config.ModeSbb, config.ModeGyt)
			return
		}

		if err := config.SetMode(mode); err != nil {
			cmd.PrintErrf("Error setting mode: %v\n", err)
			return
		}

		cmd.Printf("Mode set to: %s\n", mode)
	},
}

func init() {
	rootCmd.AddCommand(modeCmd)
}
