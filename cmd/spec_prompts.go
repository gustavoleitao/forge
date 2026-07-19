package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/huh"
)

const (
	specTypeFeature       = "feature"
	specTypeFix           = "fix"
	specTypePerformance   = "performance"
	specTypeDocumentation = "documentation"
)

// promptSpecType pergunta o tipo da especificação.
func promptSpecType() (string, error) {
	value := specTypeFeature
	field := huh.NewSelect[string]().
		Title("Tipo de especificação").
		Options(
			huh.NewOption("Feature", specTypeFeature),
			huh.NewOption("Fix", specTypeFix),
			huh.NewOption("Performance", specTypePerformance),
			huh.NewOption("Documentação", specTypeDocumentation),
		).
		Value(&value)

	if err := field.Run(); err != nil {
		return "", fmt.Errorf("lendo tipo de especificação: %w", err)
	}
	return value, nil
}

// promptSlug pergunta um slug (usado como nome do diretório da spec),
// normalizando via slugify e rejeitando entradas que fiquem vazias
// depois de normalizadas.
func promptSlug(title string) (string, error) {
	var value string
	field := huh.NewInput().
		Title(title).
		Validate(func(s string) error {
			if slugify(s) == "" {
				return fmt.Errorf("informe um slug válido (letras, números e hífen)")
			}
			return nil
		}).
		Value(&value)

	if err := field.Run(); err != nil {
		return "", fmt.Errorf("lendo slug: %w", err)
	}
	return slugify(value), nil
}

// promptInterviewAnswer pergunta a resposta do usuário durante a
// entrevista de negócio. ESC (além do ctrl+c padrão) encerra a
// entrevista ali mesmo — aborted vem true nesse caso, e answer/err não
// devem ser considerados.
func promptInterviewAnswer(title string) (answer string, aborted bool, err error) {
	var value string
	field := huh.NewText().
		Title(title).
		Description("ESC a qualquer momento encerra a entrevista e gera a especificação com o que já foi conversado.").
		Validate(requireNonEmpty("este campo é obrigatório")).
		Value(&value)

	keymap := huh.NewDefaultKeyMap()
	keymap.Quit = key.NewBinding(key.WithKeys("esc", "ctrl+c"))

	form := huh.NewForm(huh.NewGroup(field)).WithShowHelp(false).WithKeyMap(keymap)
	if runErr := form.Run(); runErr != nil {
		if errors.Is(runErr, huh.ErrUserAborted) {
			return "", true, nil
		}
		return "", false, fmt.Errorf("lendo entrada: %w", runErr)
	}
	return strings.TrimSpace(value), false, nil
}
