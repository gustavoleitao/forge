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

var specPlanCmd = &cobra.Command{
	Use:   "plan <slug>",
	Short: "Produz o plano de implementação técnico (plan.md: arquivos, classes, métodos) de uma especificação, via entrevista com o responsável técnico",
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return fmt.Errorf("informe o slug da especificação: forge spec plan <slug>")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		slug := slugify(args[0])
		if slug == "" {
			return fmt.Errorf("slug inválido: %q — use letras, números e hífen", args[0])
		}

		designBytes, err := os.ReadFile(designFilePath(slug))
		if err != nil {
			return fmt.Errorf("%s não encontrado — rode `forge spec design %s` primeiro", designFilePath(slug), slug)
		}

		priorDecisions, readDecErr := os.ReadFile(planDecisionsFilePath(slug))
		if readDecErr != nil {
			priorDecisions = nil
		}

		if _, err := os.Stat(planFilePath(slug)); err == nil {
			fmt.Printf("%s já existe.\n", planFilePath(slug))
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
			fmt.Println("Retomando a partir de decisões de uma sessão anterior (interrompida antes de gerar plan.md).")
		}

		fmt.Println("Verificando dependências...")

		claudeCheck := checkClaude()
		printDepCheck(claudeCheck)
		if !claudeCheck.ok {
			return fmt.Errorf("Claude Code é obrigatório para o forge spec plan — %s", claudeCheck.hint)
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

		fmt.Println("Conversando com o Claude Code para levantar o plano de implementação...")

		prompt, err := buildPlanInterviewPrompt(string(designBytes), string(forgeMD), cfg.Modules, string(priorDecisions))
		if err != nil {
			return err
		}
		msg, err := interviewLoop(prompt, opts, planDecisionsFilePath(slug))
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println("Escrevendo o plano de implementação...")

		finalPrompt, err := prompts.Render(prompts.PlanFinal, nil)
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

		path, err := writePlanFile(slug, body)
		if err != nil {
			return err
		}
		fmt.Printf("Plano de implementação salvo em %s\n", path)
		fmt.Printf("Decisões da entrevista salvas em %s\n", planDecisionsFilePath(slug))

		return nil
	},
}

// buildPlanInterviewPrompt monta o prompt inicial da entrevista de
// implementação: o design técnico já definido (contratos, APIs,
// mensagens), o contexto do FORGE.md, e os módulos disponíveis para
// exploração (via as ferramentas de leitura concedidas pelo --add-dir).
// priorDecisions, se não vazio, são decisões já registradas numa sessão
// anterior (specs/<slug>/plan-decisions.md) — instrui o Claude a avaliar
// se elas já bastam antes de fazer qualquer pergunta nova.
func buildPlanInterviewPrompt(designContent, forgeMD string, modules []config.Module, priorDecisions string) (string, error) {
	return prompts.Render(prompts.PlanInterview, struct {
		PriorDecisions string
		Modules        []config.Module
		ForgeMD        string
		DesignContent  string
	}{
		PriorDecisions: priorDecisions,
		Modules:        modules,
		ForgeMD:        forgeMD,
		DesignContent:  designContent,
	})
}

// planFilePath retorna o caminho de specs/<slug>/plan.md.
func planFilePath(slug string) string {
	return filepath.Join("specs", slug, "plan.md")
}

// planDecisionsFilePath retorna o caminho de
// specs/<slug>/plan-decisions.md.
func planDecisionsFilePath(slug string) string {
	return filepath.Join("specs", slug, "plan-decisions.md")
}

// writePlanFile grava o plano de implementação em specs/<slug>/plan.md.
// Assume que a ausência do arquivo já foi checada antes (ver checagem no
// início do RunE).
func writePlanFile(slug, body string) (string, error) {
	planPath := planFilePath(slug)

	if err := os.MkdirAll(filepath.Dir(planPath), 0o755); err != nil {
		return "", fmt.Errorf("criando %s: %w", filepath.Dir(planPath), err)
	}

	header := fmt.Sprintf("# Plano de implementação — %s\n\n**Criado em:** %s\n**Baseado em:** `%s`\n\n",
		slug, time.Now().UTC().Format("2006-01-02"), designFilePath(slug))

	if err := os.WriteFile(planPath, []byte(header+body+"\n"), 0o644); err != nil {
		return "", fmt.Errorf("escrevendo %s: %w", planPath, err)
	}

	return planPath, nil
}

func init() {
	specCmd.AddCommand(specPlanCmd)
}
