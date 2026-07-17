package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// version é preenchido em tempo de build via:
//
//	go build -ldflags "-X github.com/gustavoleitao/forge/cmd.version=1.0.0"
var version = "dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Exibe a versão do forge",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
