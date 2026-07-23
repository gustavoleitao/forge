package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/gustavoleitao/forge/internal/claude"
	"github.com/gustavoleitao/forge/internal/config"
)

var specImplementCmd = &cobra.Command{
	Use:   "implement <slug>",
	Short: "Executa o plano de implementação (plan.md), disparando um subagente do Claude Code por módulo afetado",
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return fmt.Errorf("informe o slug da especificação: forge spec implement <slug>")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		slug := slugify(args[0])
		if slug == "" {
			return fmt.Errorf("slug inválido: %q — use letras, números e hífen", args[0])
		}

		planBytes, err := os.ReadFile(planFilePath(slug))
		if err != nil {
			return fmt.Errorf("%s não encontrado — rode `forge spec plan %s` primeiro", planFilePath(slug), slug)
		}
		specBytes, err := os.ReadFile(specFilePath(slug))
		if err != nil {
			return fmt.Errorf("lendo %s: %w", specFilePath(slug), err)
		}
		designBytes, err := os.ReadFile(designFilePath(slug))
		if err != nil {
			return fmt.Errorf("lendo %s: %w", designFilePath(slug), err)
		}

		fmt.Println("Verificando dependências...")
		claudeCheck := checkClaude()
		printDepCheck(claudeCheck)
		if !claudeCheck.ok {
			return fmt.Errorf("Claude Code é obrigatório para o forge spec implement — %s", claudeCheck.hint)
		}
		fmt.Println()

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if cfg == nil || len(cfg.Modules) == 0 {
			return fmt.Errorf("nenhum módulo configurado — rode `forge init` para configurar os módulos do sistema")
		}

		affected, err := chooseAffectedModules(string(planBytes), cfg.Modules)
		if err != nil {
			return err
		}
		if len(affected) == 0 {
			return fmt.Errorf("nenhum módulo selecionado para implementar")
		}

		affected, err = orderModulesByDependency(string(planBytes), string(designBytes), affected)
		if err != nil {
			return err
		}

		fmt.Println("Módulos a implementar, nesta ordem:")
		for i, m := range affected {
			fmt.Printf("  %d. %s\n", i+1, m.Name)
		}
		confirm, err := promptConfirm("Confirma implementar os módulos acima? Isso vai editar arquivos de verdade nesses repositórios.")
		if err != nil {
			return err
		}
		if !confirm {
			fmt.Println("Cancelado.")
			return nil
		}

		dirs, err := ensureModuleClones(affected)
		if err != nil {
			return err
		}

		for i, m := range affected {
			fmt.Println()
			prompt := buildImplementPrompt(string(specBytes), string(designBytes), string(planBytes), m.Name)

			if specImplementSilent {
				fmt.Printf("Implementando módulo %q... (pode levar alguns minutos)\n", m.Name)
				msg, err := claude.Converse(prompt, claude.ConverseOptions{
					Dir:            dirs[i],
					PermissionMode: "acceptEdits",
				})
				if err != nil {
					return fmt.Errorf("implementando módulo %q: %w", m.Name, err)
				}
				if err := writeImplementLog(slug, m.Name, msg.Text); err != nil {
					return err
				}
			} else {
				fmt.Printf("Abrindo sessão do Claude Code para o módulo %q...\n", m.Name)
				if err := claude.RunIn(dirs[i], "--permission-mode", "acceptEdits", prompt); err != nil {
					return fmt.Errorf("implementando módulo %q: %w", m.Name, err)
				}
				if err := writeImplementLog(slug, m.Name, "Sessão interativa — revise as mudanças com `git diff` no módulo."); err != nil {
					return err
				}
			}
			fmt.Printf("✓ %s concluído\n", m.Name)

			if !specImplementSilent && i < len(affected)-1 {
				cont, err := promptConfirm(fmt.Sprintf("Módulo %q concluído. Abrir sessão do próximo módulo (%q)?", m.Name, affected[i+1].Name))
				if err != nil {
					return err
				}
				if !cont {
					fmt.Println("Parando aqui — os módulos restantes não foram implementados.")
					return nil
				}
			}
		}

		fmt.Println()
		fmt.Println("Implementação concluída para todos os módulos afetados.")
		return nil
	},
}

const affectedModulesSchema = `{"type":"object","properties":{"modules":{"type":"array","items":{"type":"string"}}},"required":["modules"]}`

// chooseAffectedModules detecta, via Claude, quais módulos configurados
// são afetados por planContent, mostra a lista ao usuário e pede
// confirmação. Se a detecção vier vazia ou o usuário não confirmar, cai
// numa seleção manual (promptModuleSelection).
func chooseAffectedModules(planContent string, modules []config.Module) ([]config.Module, error) {
	detected, err := detectAffectedModules(planContent, modules)
	if err != nil {
		return nil, err
	}

	if len(detected) > 0 {
		fmt.Println("Módulos detectados como afetados pelo plano:")
		for _, m := range detected {
			fmt.Printf("  - %s\n", m.Name)
		}
		useDetected, err := promptConfirm("Usar esses módulos?")
		if err != nil {
			return nil, err
		}
		if useDetected {
			return detected, nil
		}
	} else {
		fmt.Println("Nenhum módulo configurado foi detectado automaticamente como afetado pelo plano.")
	}

	return promptModuleSelection(modules)
}

// detectAffectedModules pergunta ao Claude, com saída estruturada (mesmo
// mecanismo de JSON Schema usado em cmd/interview.go), quais dos módulos
// configurados são afetados pelo plano de implementação.
func detectAffectedModules(planContent string, modules []config.Module) ([]config.Module, error) {
	names := make([]string, len(modules))
	for i, m := range modules {
		names[i] = m.Name
	}

	var b strings.Builder
	b.WriteString("Abaixo está um plano de implementação técnico (plan.md) e a lista de\n")
	b.WriteString("módulos que compõem o sistema. Responda quais desses módulos, pelo\n")
	b.WriteString("nome EXATO como aparece na lista, são afetados pelo plano — ou seja,\n")
	b.WriteString("têm uma seção própria de alterações nele. Não invente nomes fora da\n")
	b.WriteString("lista.\n\n")
	fmt.Fprintf(&b, "Módulos configurados: %s\n\n", strings.Join(names, ", "))
	b.WriteString("Plano de implementação:\n\n")
	b.WriteString(planContent)

	msg, err := claude.Converse(b.String(), claude.ConverseOptions{JSONSchema: affectedModulesSchema})
	if err != nil {
		return nil, err
	}

	var result struct {
		Modules []string `json:"modules"`
	}
	if err := json.Unmarshal(msg.Structured, &result); err != nil {
		return nil, fmt.Errorf("interpretando módulos afetados detectados pelo Claude: %w", err)
	}

	affected := make([]config.Module, 0, len(result.Modules))
	for _, name := range result.Modules {
		for _, m := range modules {
			if strings.EqualFold(m.Name, name) {
				affected = append(affected, m)
				break
			}
		}
	}
	return affected, nil
}

const moduleOrderSchema = `{"type":"object","properties":{"order":{"type":"array","items":{"type":"string"}}},"required":["order"]}`

// orderModulesByDependency pergunta ao Claude, com saída estruturada, a
// melhor ordem de implementação entre modules: sempre que possível, o
// módulo do qual os outros dependem (ex.: a API consumida por um
// frontend) vem antes de quem depende dele (ex.: o frontend), pra esse já
// encontrar o contrato pronto ao ser implementado. Se a resposta do
// Claude vier incompleta (faltando algum módulo), os que faltarem entram
// no final, na ordem original — nunca perdemos um módulo escolhido pelo
// usuário por causa de uma resposta incompleta.
func orderModulesByDependency(planContent, designContent string, modules []config.Module) ([]config.Module, error) {
	if len(modules) <= 1 {
		return modules, nil
	}

	names := make([]string, len(modules))
	for i, m := range modules {
		names[i] = m.Name
	}

	var b strings.Builder
	b.WriteString("Abaixo estão o design técnico (design.md) e o plano de implementação\n")
	b.WriteString("(plan.md) de uma mudança que afeta os módulos listados a seguir.\n")
	b.WriteString("Determine a MELHOR ORDEM para implementá-los: sempre que possível, o\n")
	b.WriteString("módulo do qual os outros dependem deve vir ANTES de quem depende dele\n")
	b.WriteString("— ex.: se um módulo expõe uma API e outro a consome (ex.: backend e\n")
	b.WriteString("frontend), implemente primeiro o que é consumido (a API), pra que o\n")
	b.WriteString("consumidor já encontre o contrato pronto. Baseie-se nos contratos e\n")
	b.WriteString("integrações descritos no design.md/plan.md para identificar quem\n")
	b.WriteString("depende de quem. Se não houver dependência clara entre alguns\n")
	b.WriteString("módulos, mantenha entre eles a ordem em que aparecem na lista abaixo.\n")
	b.WriteString("Responda com TODOS os módulos da lista, sem omitir nenhum, cada nome\n")
	b.WriteString("EXATO como aparece.\n\n")
	fmt.Fprintf(&b, "Módulos a ordenar: %s\n\n", strings.Join(names, ", "))
	b.WriteString("Design técnico (design.md):\n\n")
	b.WriteString(designContent)
	b.WriteString("\n\nPlano de implementação (plan.md):\n\n")
	b.WriteString(planContent)

	msg, err := claude.Converse(b.String(), claude.ConverseOptions{JSONSchema: moduleOrderSchema})
	if err != nil {
		return nil, err
	}

	var result struct {
		Order []string `json:"order"`
	}
	if err := json.Unmarshal(msg.Structured, &result); err != nil {
		return nil, fmt.Errorf("interpretando ordem de implementação sugerida pelo Claude: %w", err)
	}

	ordered := make([]config.Module, 0, len(modules))
	used := make(map[string]bool, len(modules))
	for _, name := range result.Order {
		for _, m := range modules {
			if !used[m.Name] && strings.EqualFold(m.Name, name) {
				ordered = append(ordered, m)
				used[m.Name] = true
				break
			}
		}
	}
	for _, m := range modules {
		if !used[m.Name] {
			ordered = append(ordered, m)
		}
	}
	return ordered, nil
}

// buildImplementPrompt monta o prompt de implementação para o módulo
// moduleName: contexto completo (spec/design/plan inteiros, para o
// subagente entender o panorama), com instrução explícita de implementar
// só a seção daquele módulo.
func buildImplementPrompt(specContent, designContent, planContent, moduleName string) string {
	var b strings.Builder

	fmt.Fprintf(&b, "Você é o subagente responsável por implementar, no módulo %q, a\n", moduleName)
	b.WriteString("parte que lhe cabe do plano de implementação abaixo. Você está rodando\n")
	b.WriteString("com o diretório de trabalho já dentro do repositório desse módulo —\n")
	b.WriteString("edite e crie arquivos de verdade, aqui mesmo.\n\n")

	b.WriteString("Regras importantes:\n")
	fmt.Fprintf(&b, "- Implemente SOMENTE o que estiver descrito para o módulo %q. As\n", moduleName)
	b.WriteString("  seções de outros módulos são responsabilidade de outro subagente,\n")
	b.WriteString("  rodando isolado no repositório de cada um — ignore-as.\n")
	b.WriteString("- Os contratos definidos no design.md e o plano em plan.md são um\n")
	b.WriteString("  requisito fixo — não os questione, implemente-os.\n")
	b.WriteString("- Inclua os testes descritos na subseção de testes do seu módulo.\n")
	b.WriteString("- Módulos dos quais este depende (ex.: uma API que este consome) já\n")
	b.WriteString("  podem ter sido implementados antes deste, nessa ordem, exatamente\n")
	b.WriteString("  como descrito no plano — pode contar com os contratos deles já\n")
	b.WriteString("  estarem prontos de verdade, não só no papel.\n")
	b.WriteString("- Ao final, resuma em texto curto o que foi alterado/criado.\n\n")

	b.WriteString("Especificação de negócio (spec.md):\n\n")
	b.WriteString(specContent)
	b.WriteString("\n\nDesign técnico (design.md):\n\n")
	b.WriteString(designContent)
	b.WriteString("\n\nPlano de implementação completo (plan.md):\n\n")
	b.WriteString(planContent)
	fmt.Fprintf(&b, "\n\nImplemente agora a parte do módulo %q.", moduleName)

	return b.String()
}

// implementLogFilePath retorna o caminho de
// specs/<slug>/implement/<module-name>.md.
func implementLogFilePath(slug, moduleName string) string {
	return filepath.Join("specs", slug, "implement", moduleName+".md")
}

// writeImplementLog grava o resumo do que o subagente de moduleName
// alterou, sobrescrevendo qualquer execução anterior para o mesmo módulo.
func writeImplementLog(slug, moduleName, summary string) error {
	path := implementLogFilePath(slug, moduleName)

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("criando %s: %w", filepath.Dir(path), err)
	}

	header := fmt.Sprintf("# Implementação — %s / %s\n\n**Executado em:** %s\n\n",
		slug, moduleName, time.Now().UTC().Format("2006-01-02 15:04:05 MST"))

	if err := os.WriteFile(path, []byte(header+strings.TrimSpace(summary)+"\n"), 0o644); err != nil {
		return fmt.Errorf("escrevendo %s: %w", path, err)
	}
	return nil
}

var specImplementSilent bool

func init() {
	specImplementCmd.Flags().BoolVar(&specImplementSilent, "silent", false,
		"roda sem abrir a TUI do Claude Code — não-interativo, sem pausas entre módulos")
	specCmd.AddCommand(specImplementCmd)
}
