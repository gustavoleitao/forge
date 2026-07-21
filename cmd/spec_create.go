package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/gustavoleitao/forge/internal/claude"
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

		prompt := buildInterviewPrompt(specType, name, description, string(forgeMD), string(priorDecisions))
		msg, err := interviewLoop(prompt, claude.ConverseOptions{}, specDecisionsFilePath(slug))
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println("Escrevendo a especificação...")

		final, err := claude.Converse(finalSpecPrompt, claude.ConverseOptions{SessionID: msg.SessionID})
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

const finalSpecPrompt = `Com base em toda a conversa acima, escreva o corpo da especificação de
negócio desta funcionalidade em Markdown. Não repita um título de nível 1
nem o tipo/data — isso já é adicionado separadamente. Estruture com
seções como contexto/problema, objetivo, critérios de aceite do ponto de
vista de negócio, e qualquer outra informação relevante levantada na
conversa. Responda APENAS com o conteúdo Markdown do corpo — sem nenhum
texto antes ou depois.`

// buildInterviewPrompt monta o prompt inicial da entrevista de negócio.
// priorDecisions, se não vazio, são decisões já registradas numa sessão
// anterior (specs/<slug>/spec-decisions.md) — instrui o Claude a avaliar
// se elas já bastam antes de fazer qualquer pergunta nova.
func buildInterviewPrompt(specType, name, description, forgeMD, priorDecisions string) string {
	var b strings.Builder

	b.WriteString("Você vai conduzir uma entrevista curta para entender a fundo, do ponto de\n")
	b.WriteString("vista de NEGÓCIO, a demanda abaixo antes de uma especificação ser escrita.\n\n")
	b.WriteString("Regras importantes:\n")
	b.WriteString("- Faça UMA pergunta de cada vez, esperando a resposta antes da próxima.\n")
	b.WriteString("- Perguntas só sobre negócio: o quê, por quê, para quem, que problema\n")
	b.WriteString("  resolve, que valor gera, critérios de sucesso. NUNCA pergunte sobre\n")
	b.WriteString("  tecnologia, arquitetura, banco de dados, API ou qualquer detalhe técnico\n")
	b.WriteString("  de implementação.\n")
	b.WriteString("- Em cada rodada, estime quantas perguntas ainda faltam depois dessa (pode\n")
	b.WriteString("  mudar conforme as respostas).\n")
	b.WriteString("- NÃO persiga entendimento perfeito: depois de cobrir o essencial (problema,\n")
	b.WriteString("  público-alvo, valor gerado, critério de sucesso), prefira concluir a\n")
	b.WriteString("  marcar done=true em vez de fazer mais uma pergunta.\n\n")

	if priorDecisions != "" {
		b.WriteString("Decisões já registradas numa sessão anterior:\n\n")
		b.WriteString(priorDecisions)
		b.WriteString("\n\nSe essas decisões já cobrem tudo que é necessário para escrever a\n")
		b.WriteString("especificação, responda done=true imediatamente, sem perguntar nada.\n")
		b.WriteString("Caso contrário, pergunte SOMENTE sobre o que ainda estiver faltando ou\n")
		b.WriteString("pouco claro — não repita perguntas já respondidas acima.\n\n")
	}

	if forgeMD != "" {
		b.WriteString("Contexto do sistema (FORGE.md):\n\n")
		b.WriteString(forgeMD)
		b.WriteString("\n\n")
	}

	fmt.Fprintf(&b, "Tipo de especificação: %s\n", specTypeLabels[specType])
	fmt.Fprintf(&b, "Nome da funcionalidade: %s\n\n", name)
	b.WriteString("Descrição inicial dada pelo usuário:\n\n")
	b.WriteString(description)
	b.WriteString("\n\nFaça a primeira pergunta agora.")

	return b.String()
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
