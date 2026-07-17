package cmd

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
)

// requireNonEmpty gera um validador huh que rejeita entradas em branco.
func requireNonEmpty(msg string) func(string) error {
	return func(s string) error {
		if strings.TrimSpace(s) == "" {
			return fmt.Errorf("%s", msg)
		}
		return nil
	}
}

// promptConfirm é um huh.Confirm sim/não genérico.
func promptConfirm(title string) (bool, error) {
	value := false
	field := huh.NewConfirm().Title(title).Value(&value)
	if err := field.Run(); err != nil {
		return false, fmt.Errorf("lendo confirmação: %w", err)
	}
	return value, nil
}

// promptText é um huh.Input genérico de uma linha, com validação de
// campo não vazio.
func promptText(title string) (string, error) {
	var value string
	field := huh.NewInput().
		Title(title).
		Validate(requireNonEmpty("este campo é obrigatório")).
		Value(&value)

	if err := field.Run(); err != nil {
		return "", fmt.Errorf("lendo entrada: %w", err)
	}
	return strings.TrimSpace(value), nil
}
