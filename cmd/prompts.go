package cmd

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"

	"github.com/gustavoleitao/forge/internal/config"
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

// promptGitLabProject pergunta o caminho de um projeto GitLab (ex.:
// "grupo/subgrupo/projeto"), validando que não está vazio e que tem o
// formato de path (contém ao menos uma barra).
func promptGitLabProject(title string) (string, error) {
	var value string
	field := huh.NewInput().
		Title(title).
		Validate(func(s string) error {
			s = strings.TrimSpace(s)
			if s == "" {
				return fmt.Errorf("este campo é obrigatório")
			}
			if !strings.Contains(s, "/") {
				return fmt.Errorf("use o formato grupo/projeto")
			}
			return nil
		}).
		Value(&value)

	if err := field.Run(); err != nil {
		return "", fmt.Errorf("lendo entrada: %w", err)
	}
	return strings.TrimSpace(value), nil
}

// promptModuleSelection pergunta quais módulos, dentre os configurados,
// devem ser selecionados — usado como alternativa manual quando a
// detecção automática de módulos afetados por um plano não é aceita.
func promptModuleSelection(modules []config.Module) ([]config.Module, error) {
	options := make([]huh.Option[string], len(modules))
	for i, m := range modules {
		options[i] = huh.NewOption(m.Name, m.Name)
	}

	var selected []string
	field := huh.NewMultiSelect[string]().
		Title("Selecione os módulos a implementar").
		Options(options...).
		Value(&selected)

	if err := field.Run(); err != nil {
		return nil, fmt.Errorf("lendo seleção de módulos: %w", err)
	}

	result := make([]config.Module, 0, len(selected))
	for _, name := range selected {
		for _, m := range modules {
			if m.Name == name {
				result = append(result, m)
				break
			}
		}
	}
	return result, nil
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
