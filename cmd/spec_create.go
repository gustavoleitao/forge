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
)

// maxInterviewQuestions é o teto de perguntas da entrevista: garante que
// ela sempre termina, mesmo que o Claude nunca marque done=true por
// conta própria.
const maxInterviewQuestions = 8

const interviewSchema = `{"type":"object","properties":{"done":{"type":"boolean"},"question":{"type":"string"},"estimated_remaining":{"type":"integer"}},"required":["done","question","estimated_remaining"]}`

// interviewTurn é a saída estruturada de uma rodada da entrevista.
type interviewTurn struct {
	Done               bool   `json:"done"`
	Question           string `json:"question"`
	EstimatedRemaining int    `json:"estimated_remaining"`
}

var specTypeLabels = map[string]string{
	specTypeFeature:       "Feature",
	specTypeFix:           "Fix",
	specTypePerformance:   "Performance",
	specTypeDocumentation: "Documentação",
}

var specCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Cria uma nova especificação de funcionalidade, via entrevista de negócio com o Claude Code",
	RunE: func(cmd *cobra.Command, args []string) error {
		claudeCheck := checkClaude()
		if !claudeCheck.ok {
			return fmt.Errorf("Claude Code é obrigatório para o forge spec create — %s", claudeCheck.hint)
		}

		specType, err := promptSpecType()
		if err != nil {
			return err
		}

		name, err := promptText("Nome da funcionalidade")
		if err != nil {
			return err
		}

		slug, err := promptSlug("Slug da especificação (ex.: notificacao-pedido-aprovado)")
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

		msg, err := claude.Converse(buildInterviewPrompt(specType, name, description, string(forgeMD)), "", interviewSchema)
		if err != nil {
			return err
		}
		turn, err := parseInterviewTurn(msg)
		if err != nil {
			return err
		}

		count := 0
		aborted := false
		for !turn.Done && count < maxInterviewQuestions {
			count++
			fmt.Println()
			fmt.Printf("Pergunta %d (~%d restante(s) estimada(s))\n\n", count, turn.EstimatedRemaining)
			fmt.Println(turn.Question)

			answer, escaped, err := promptInterviewAnswer("Sua resposta")
			if err != nil {
				return err
			}
			if escaped {
				aborted = true
				break
			}

			fmt.Println()
			fmt.Println("Enviando resposta e aguardando a próxima pergunta do Claude...")

			msg, err = claude.Converse(answer, msg.SessionID, interviewSchema)
			if err != nil {
				return err
			}
			turn, err = parseInterviewTurn(msg)
			if err != nil {
				return err
			}
		}

		switch {
		case aborted:
			fmt.Println()
			fmt.Println("Entrevista encerrada por você — seguindo com o que já foi conversado.")
		case !turn.Done && count >= maxInterviewQuestions:
			fmt.Println()
			fmt.Println("Limite de perguntas atingido — encerrando a entrevista automaticamente.")
		}

		fmt.Println()
		fmt.Println("Escrevendo a especificação...")

		final, err := claude.Converse(finalSpecPrompt, msg.SessionID, "")
		if err != nil {
			return err
		}
		body := stripMarkdownFence(final.Text)

		path, err := writeSpecFile(specType, name, slug, body)
		if err != nil {
			return err
		}

		fmt.Printf("Especificação salva em %s\n", path)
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
func buildInterviewPrompt(specType, name, description, forgeMD string) string {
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

// parseInterviewTurn interpreta a saída estruturada de uma rodada da
// entrevista.
func parseInterviewTurn(msg *claude.Message) (interviewTurn, error) {
	var turn interviewTurn
	if err := json.Unmarshal(msg.Structured, &turn); err != nil {
		return interviewTurn{}, fmt.Errorf("interpretando resposta estruturada do Claude: %w", err)
	}
	return turn, nil
}

// writeSpecFile grava a especificação em specs/<slug>/spec.md, criando o
// diretório se necessário. Pergunta antes de sobrescrever um arquivo já
// existente.
func writeSpecFile(specType, name, slug, body string) (string, error) {
	specDir := filepath.Join("specs", slug)
	specPath := filepath.Join(specDir, "spec.md")

	if _, err := os.Stat(specPath); err == nil {
		overwrite, err := promptConfirm(fmt.Sprintf("%s já existe. Sobrescrever?", specPath))
		if err != nil {
			return "", err
		}
		if !overwrite {
			return "", fmt.Errorf("operação cancelada")
		}
	}

	if err := os.MkdirAll(specDir, 0o755); err != nil {
		return "", fmt.Errorf("criando %s: %w", specDir, err)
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
