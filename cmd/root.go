package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "forge",
	Short: "forge conduz a criação de especificações de sistema (SDD) com o Claude Code",
	Long: `forge é um CLI que estrutura o processo de Spec-Driven Development (SDD):
gera e organiza os artefatos de especificação de um projeto e orquestra o
Claude Code para conduzir, junto ao usuário, a escrita e o refinamento
dessas especificações.`,
	// O erro já é impresso por Execute() abaixo; evita imprimir "Error: ..."
	// duas vezes e o bloco de Usage para erros que não são de uso de flags.
	SilenceErrors: true,
	SilenceUsage:  true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
