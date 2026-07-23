package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/gustavoleitao/forge/internal/claude"
	"github.com/gustavoleitao/forge/internal/config"
	"github.com/gustavoleitao/forge/prompts"
)

var specDesignCmd = &cobra.Command{
	Use:   "design <slug>",
	Short: "Produz o design técnico (design.md: contratos, APIs, mensagens) de uma especificação, via entrevista com o responsável técnico",
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return fmt.Errorf("informe o slug da especificação: forge spec design <slug>")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		slug := slugify(args[0])
		if slug == "" {
			return fmt.Errorf("slug inválido: %q — use letras, números e hífen", args[0])
		}

		specBytes, err := os.ReadFile(specFilePath(slug))
		if err != nil {
			return fmt.Errorf("%s não encontrado — rode `forge spec create %s` primeiro", specFilePath(slug), slug)
		}

		priorDecisions, readDecErr := os.ReadFile(designDecisionsFilePath(slug))
		if readDecErr != nil {
			priorDecisions = nil
		}

		existingOutputs := false
		if _, err := os.Stat(designFilePath(slug)); err == nil {
			existingOutputs = true
		}
		if existingOutputs {
			fmt.Printf("%s já existe.\n", designFilePath(slug))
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
			fmt.Println("Retomando a partir de decisões de uma sessão anterior (interrompida antes de gerar design.md).")
		}

		fmt.Println("Verificando dependências...")

		claudeCheck := checkClaude()
		printDepCheck(claudeCheck)
		if !claudeCheck.ok {
			return fmt.Errorf("Claude Code é obrigatório para o forge spec design — %s", claudeCheck.hint)
		}

		fmt.Println()

		forgeMD, readErr := os.ReadFile("FORGE.md")
		if readErr != nil {
			fmt.Println("(FORGE.md não encontrado — a entrevista vai seguir sem esse contexto extra.)")
			forgeMD = nil
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if cfg == nil {
			cfg = &config.Config{}
		}

		dirs, err := ensureModuleClones(cfg.Modules)
		if err != nil {
			return err
		}

		opts := claude.ConverseOptions{AddDirs: dirs, PermissionMode: "plan"}

		fmt.Println("Conversando com o Claude Code para levantar o desenho técnico...")

		prompt, err := buildDesignInterviewPrompt(string(specBytes), string(forgeMD), cfg.Modules, string(priorDecisions))
		if err != nil {
			return err
		}
		msg, err := interviewLoop(prompt, opts, designDecisionsFilePath(slug))
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println("Escrevendo o design técnico...")

		finalPrompt, err := prompts.Render(prompts.DesignFinal, nil)
		if err != nil {
			return err
		}
		finalOpts := opts
		finalOpts.SessionID = msg.SessionID
		final, err := claude.Converse(finalPrompt, finalOpts)
		if err != nil {
			return err
		}
		body := stripMarkdownFence(final.Text)

		path, err := writeDesignFile(slug, body)
		if err != nil {
			return err
		}
		fmt.Printf("Design técnico salvo em %s\n", path)
		fmt.Printf("Decisões da entrevista salvas em %s\n", designDecisionsFilePath(slug))

		return nil
	},
}

// buildDesignInterviewPrompt monta o prompt inicial da entrevista
// técnica: a especificação de negócio já respondida, o contexto do
// FORGE.md, e os módulos disponíveis para exploração (via as
// ferramentas de leitura concedidas pelo --add-dir). priorDecisions, se
// não vazio, são decisões já registradas numa sessão anterior
// (specs/<slug>/design-decisions.md) — instrui o Claude a avaliar se
// elas já bastam antes de fazer qualquer pergunta nova.
func buildDesignInterviewPrompt(specContent, forgeMD string, modules []config.Module, priorDecisions string) (string, error) {
	return prompts.Render(prompts.DesignInterview, struct {
		PriorDecisions string
		Modules        []config.Module
		ForgeMD        string
		SpecContent    string
	}{
		PriorDecisions: priorDecisions,
		Modules:        modules,
		ForgeMD:        forgeMD,
		SpecContent:    specContent,
	})
}

// designFilePath retorna o caminho de specs/<slug>/design.md.
func designFilePath(slug string) string {
	return filepath.Join("specs", slug, "design.md")
}

// designDecisionsFilePath retorna o caminho de
// specs/<slug>/design-decisions.md.
func designDecisionsFilePath(slug string) string {
	return filepath.Join("specs", slug, "design-decisions.md")
}

// writeDesignFile grava o design técnico em specs/<slug>/design.md.
// Assume que a ausência do arquivo já foi checada antes (ver checagem
// no início do RunE).
func writeDesignFile(slug, body string) (string, error) {
	designPath := designFilePath(slug)

	if err := os.MkdirAll(filepath.Dir(designPath), 0o755); err != nil {
		return "", fmt.Errorf("criando %s: %w", filepath.Dir(designPath), err)
	}

	header := fmt.Sprintf("# Design técnico — %s\n\n**Criado em:** %s\n**Baseado em:** `%s`\n\n",
		slug, time.Now().UTC().Format("2006-01-02"), specFilePath(slug))

	if err := os.WriteFile(designPath, []byte(header+body+"\n"), 0o644); err != nil {
		return "", fmt.Errorf("escrevendo %s: %w", designPath, err)
	}

	return designPath, nil
}

func init() {
	specCmd.AddCommand(specDesignCmd)
}
