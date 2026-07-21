package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/gustavoleitao/forge/internal/claude"
	"github.com/gustavoleitao/forge/internal/config"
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

		prompt := buildPlanInterviewPrompt(string(designBytes), string(forgeMD), cfg.Modules, string(priorDecisions))
		msg, err := interviewLoop(prompt, opts, planDecisionsFilePath(slug))
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println("Escrevendo o plano de implementação...")

		finalOpts := opts
		finalOpts.SessionID = msg.SessionID
		final, err := claude.Converse(finalPlanPrompt, finalOpts)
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

const finalPlanPrompt = `Com base em toda a conversa e na exploração do código acima, escreva o
corpo de um plan.md: o plano de implementação técnico, organizado em
uma seção por serviço/módulo AFETADO (só os que realmente precisam
mudar — não liste módulos irrelevantes). Para cada serviço, seja
específico e concreto (cite nomes reais de arquivos, endpoints, classes
etc. quando encontrados na exploração, em vez de descrições genéricas):

- Arquivos e/ou classes/módulos a serem criados ou alterados
- Métodos/funções a serem criados ou alterados, com uma descrição breve
  do que cada um faz
- Como os contratos definidos no design.md (APIs, mensagens/eventos) se
  encaixam na estrutura de código existente
- Outros pontos de implementação relevantes (migrações, configuração, etc.)
- Testes unitários a serem escritos (ou atualizados): SEMPRE inclua esta
  subseção para todo serviço/módulo afetado, mesmo que as demais sejam
  curtas — nunca a omita. O objetivo é cobrir o maior número de linhas
  possível do código criado/alterado, e cobrir explicitamente cada regra
  de negócio citada na especificação/design (casos de sucesso, de borda
  e de erro). Descreva os cenários em termos de comportamento esperado
  (entrada/situação → resultado esperado), não apenas nomes de função de
  teste.

Os contratos definidos no design.md são um requisito fixo — não os
questione nem proponha alterá-los, só detalhe como implementá-los. Não
repita um título de nível 1 nem o design técnico — isso já está em outro
arquivo. Responda APENAS com o conteúdo Markdown do corpo — sem nenhum
texto antes ou depois.`

// buildPlanInterviewPrompt monta o prompt inicial da entrevista de
// implementação: o design técnico já definido (contratos, APIs,
// mensagens), o contexto do FORGE.md, e os módulos disponíveis para
// exploração (via as ferramentas de leitura concedidas pelo --add-dir).
// priorDecisions, se não vazio, são decisões já registradas numa sessão
// anterior (specs/<slug>/plan-decisions.md) — instrui o Claude a avaliar
// se elas já bastam antes de fazer qualquer pergunta nova.
func buildPlanInterviewPrompt(designContent, forgeMD string, modules []config.Module, priorDecisions string) string {
	var b strings.Builder

	b.WriteString("Você vai conduzir uma entrevista técnica curta com o responsável técnico\n")
	b.WriteString("para levantar o PLANO DE IMPLEMENTAÇÃO do design técnico abaixo — no\n")
	b.WriteString("espírito do \"plan mode\": explore o código real dos módulos disponíveis\n")
	b.WriteString("antes e durante a entrevista, para embasar suas perguntas em informações\n")
	b.WriteString("reais do sistema (arquivos, classes, métodos, convenções), em vez de\n")
	b.WriteString("perguntas genéricas.\n\n")

	b.WriteString("Regras importantes:\n")
	b.WriteString("- Você tem ferramentas de leitura (Read/Glob/Grep, sem escrita) nos\n")
	b.WriteString("  módulos listados abaixo, cada um numa pasta irmã do diretório atual.\n")
	b.WriteString("  Use-as para investigar antes de perguntar.\n")
	b.WriteString("- O design técnico abaixo (contratos, APIs, mensagens/eventos) já está\n")
	b.WriteString("  definido e é um requisito FIXO — não questione nem renegocie contratos.\n")
	b.WriteString("  Vá direto à IMPLEMENTAÇÃO: em quais arquivos/classes/módulos mexer,\n")
	b.WriteString("  quais métodos/funções criar ou alterar, migrações, configuração.\n")
	b.WriteString("- Sempre que possível, formule a pergunta com opções explícitas (ex.:\n")
	b.WriteString("  \"A) ...  B) ...  C) outra abordagem\"), incluindo sempre uma opção\n")
	b.WriteString("  \"Claude decide\" (deixar a critério do Claude, sem detalhar) — em vez\n")
	b.WriteString("  de perguntas totalmente abertas. Facilita uma resposta rápida do\n")
	b.WriteString("  responsável técnico. Só deixe a pergunta aberta quando não houver um\n")
	b.WriteString("  conjunto razoável de opções para oferecer.\n")
	b.WriteString("- Faça UMA pergunta de cada vez, esperando a resposta antes da próxima.\n")
	b.WriteString("- Em cada rodada, estime quantas perguntas ainda faltam depois dessa\n")
	b.WriteString("  (pode mudar conforme as respostas).\n")
	b.WriteString("- NÃO persiga detalhamento perfeito: depois de cobrir o essencial por\n")
	b.WriteString("  serviço afetado, prefira concluir a marcar done=true em vez de fazer\n")
	b.WriteString("  mais uma pergunta.\n\n")

	if priorDecisions != "" {
		b.WriteString("Decisões já registradas numa sessão anterior:\n\n")
		b.WriteString(priorDecisions)
		b.WriteString("\n\nSe essas decisões já cobrem tudo que é necessário para escrever o\n")
		b.WriteString("plano, responda done=true imediatamente, sem perguntar nada. Caso\n")
		b.WriteString("contrário, pergunte SOMENTE sobre o que ainda estiver faltando ou\n")
		b.WriteString("pouco claro — não repita perguntas já respondidas acima.\n\n")
	}

	if len(modules) > 0 {
		b.WriteString("Módulos disponíveis para exploração:\n")
		for _, m := range modules {
			fmt.Fprintf(&b, "- %s (../%s)\n", m.Name, m.Name)
		}
		b.WriteString("\n")
	}

	if forgeMD != "" {
		b.WriteString("Contexto do sistema (FORGE.md):\n\n")
		b.WriteString(forgeMD)
		b.WriteString("\n\n")
	}

	b.WriteString("Design técnico já definido (design.md):\n\n")
	b.WriteString(designContent)
	b.WriteString("\n\nExplore o que for necessário e faça a primeira pergunta de implementação agora.")

	return b.String()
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
