package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/gustavoleitao/forge/internal/claude"
	"github.com/gustavoleitao/forge/prompts"
)

var specTypeLabels = map[string]string{
	specTypeFeature:       "Feature",
	specTypeFix:           "Fix",
	specTypePerformance:   "Performance",
	specTypeDocumentation: "Documentação",
}

var specCreateCmd = &cobra.Command{
	Use:   "create <slug>",
	Short: "Cria uma nova especificação de funcionalidade, via entrevista de negócio com o Claude Code",
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return fmt.Errorf("informe o slug da especificação: forge spec create <slug>")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		slug := slugify(args[0])
		if slug == "" {
			return fmt.Errorf("slug inválido: %q — use letras, números e hífen", args[0])
		}

		priorDecisions, readErr := os.ReadFile(specDecisionsFilePath(slug))
		if readErr != nil {
			priorDecisions = nil
		}

		if _, err := os.Stat(specFilePath(slug)); err == nil {
			fmt.Printf("%s já existe.\n", specFilePath(slug))
			if len(priorDecisions) > 0 {
				fmt.Println("Decisões de uma sessão anterior serão usadas como contexto — o Claude só vai perguntar o que ainda faltar.")
			}
			cont, err := promptConfirm("Continuar e atualizar?")
			if err != nil {
				return err
			}
			if !cont {
				return fmt.Errorf("operação cancelada")
			}
		} else if len(priorDecisions) > 0 {
			fmt.Println("Retomando a partir de decisões de uma sessão anterior (interrompida antes de gerar spec.md).")
		}

		fmt.Println("Verificando dependências...")

		claudeCheck := checkClaude()
		printDepCheck(claudeCheck)
		if !claudeCheck.ok {
			return fmt.Errorf("Claude Code é obrigatório para o forge spec create — %s", claudeCheck.hint)
		}

		fmt.Println()

		specType, err := promptSpecType()
		if err != nil {
			return err
		}

		name, err := promptText("Nome da funcionalidade")
		if err != nil {
			return err
		}

		description, err := promptTextArea("Descreva a funcionalidade (texto livre)")
		if err != nil {
			return err
		}

		forgeMD, readErr := os.ReadFile("FORGE.md")
		if readErr != nil {
			fmt.Println("(FORGE.md não encontrado — a entrevista vai seguir sem esse contexto extra.)")
			forgeMD = nil
		}

		fmt.Println()
		fmt.Println("Conversando com o Claude Code para entender melhor a demanda...")

		prompt, err := buildInterviewPrompt(specType, name, description, string(forgeMD), string(priorDecisions))
		if err != nil {
			return err
		}
		msg, err := interviewLoop(prompt, claude.ConverseOptions{}, specDecisionsFilePath(slug))
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println("Escrevendo a especificação...")

		finalPrompt, err := prompts.Render(prompts.SpecFinal, nil)
		if err != nil {
			return err
		}
		final, err := claude.Converse(finalPrompt, claude.ConverseOptions{SessionID: msg.SessionID})
		if err != nil {
			return err
		}
		body := stripMarkdownFence(final.Text)

		path, err := writeSpecFile(specType, name, slug, body)
		if err != nil {
			return err
		}

		fmt.Printf("Especificação salva em %s\n", path)
		fmt.Printf("Decisões da entrevista salvas em %s\n", specDecisionsFilePath(slug))
		return nil
	},
}

// buildInterviewPrompt monta o prompt inicial da entrevista de negócio.
// priorDecisions, se não vazio, são decisões já registradas numa sessão
// anterior (specs/<slug>/spec-decisions.md) — instrui o Claude a avaliar
// se elas já bastam antes de fazer qualquer pergunta nova.
func buildInterviewPrompt(specType, name, description, forgeMD, priorDecisions string) (string, error) {
	return prompts.Render(prompts.SpecInterview, struct {
		PriorDecisions string
		ForgeMD        string
		SpecTypeLabel  string
		Name           string
		Description    string
	}{
		PriorDecisions: priorDecisions,
		ForgeMD:        forgeMD,
		SpecTypeLabel:  specTypeLabels[specType],
		Name:           name,
		Description:    description,
	})
}

// specFilePath retorna o caminho de specs/<slug>/spec.md.
func specFilePath(slug string) string {
	return filepath.Join("specs", slug, "spec.md")
}

// specDecisionsFilePath retorna o caminho de
// specs/<slug>/spec-decisions.md.
func specDecisionsFilePath(slug string) string {
	return filepath.Join("specs", slug, "spec-decisions.md")
}

// writeSpecFile grava a especificação em specs/<slug>/spec.md, criando o
// diretório se necessário. Assume que a ausência do arquivo já foi
// checada antes (ver checagem no início do RunE).
func writeSpecFile(specType, name, slug, body string) (string, error) {
	specPath := specFilePath(slug)

	if err := os.MkdirAll(filepath.Dir(specPath), 0o755); err != nil {
		return "", fmt.Errorf("criando %s: %w", filepath.Dir(specPath), err)
	}

	header := fmt.Sprintf("# %s\n\n**Tipo:** %s\n**Criado em:** %s\n\n",
		name, specTypeLabels[specType], time.Now().UTC().Format("2006-01-02"))

	if err := os.WriteFile(specPath, []byte(header+body+"\n"), 0o644); err != nil {
		return "", fmt.Errorf("escrevendo %s: %w", specPath, err)
	}

	return specPath, nil
}

func init() {
	specCmd.AddCommand(specCreateCmd)
}
