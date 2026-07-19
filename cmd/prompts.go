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

// promptTextArea é um huh.Text genérico (multi-linha), com validação de
// campo não vazio.
func promptTextArea(title string) (string, error) {
	var value string
	field := huh.NewText().
		Title(title).
		Validate(requireNonEmpty("este campo é obrigatório")).
		Value(&value)

	if err := field.Run(); err != nil {
		return "", fmt.Errorf("lendo entrada: %w", err)
	}
	return strings.TrimSpace(value), nil
}

// accentReplacer remove acentos comuns em português antes do slugify,
// pra não perder as letras (ex.: "notificação" -> "notificacao", não
// "notifica-o").
var accentReplacer = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a",
	"é", "e", "ê", "e",
	"í", "i",
	"ó", "o", "ô", "o", "õ", "o",
	"ú", "u", "ü", "u",
	"ç", "c",
)

// slugify normaliza s para um slug de diretório: minúsculas, sem
// acentos, apenas letras/números/hífen — espaços e outros separadores
// viram hífen.
func slugify(s string) string {
	s = accentReplacer.Replace(strings.ToLower(strings.TrimSpace(s)))

	var b strings.Builder
	lastHyphen := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			lastHyphen = false
		default:
			if !lastHyphen && b.Len() > 0 {
				b.WriteByte('-')
				lastHyphen = true
			}
		}
	}

	return strings.TrimSuffix(b.String(), "-")
}
