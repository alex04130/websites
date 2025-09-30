package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func versionPrint() {
	fmt.Println("L_login developing version: v0.0.0001")
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of L_login",
	Long:  `All software has versions.`,
	Run: func(cmd *cobra.Command, args []string) {
		versionPrint()
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
