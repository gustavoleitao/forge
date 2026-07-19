package cmd

import "github.com/spf13/cobra"

var specCmd = &cobra.Command{
	Use:   "spec",
	Short: "Comandos relacionados a especificações de funcionalidades",
}

func init() {
	rootCmd.AddCommand(specCmd)
}
