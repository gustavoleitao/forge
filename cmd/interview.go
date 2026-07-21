package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gustavoleitao/forge/internal/claude"
)

// maxInterviewQuestions é o teto de perguntas de uma entrevista: garante
// que ela sempre termina, mesmo que o Claude nunca marque done=true por
// conta própria.
const maxInterviewQuestions = 8

const interviewSchema = `{"type":"object","properties":{"done":{"type":"boolean"},"question":{"type":"string"},"estimated_remaining":{"type":"integer"}},"required":["done","question","estimated_remaining"]}`

// interviewTurn é a saída estruturada de uma rodada de entrevista.
type interviewTurn struct {
	Done               bool   `json:"done"`
	Question           string `json:"question"`
	EstimatedRemaining int    `json:"estimated_remaining"`
}

// parseInterviewTurn interpreta a saída estruturada de uma rodada de
// entrevista.
func parseInterviewTurn(msg *claude.Message) (interviewTurn, error) {
	var turn interviewTurn
	if err := json.Unmarshal(msg.Structured, &turn); err != nil {
		return interviewTurn{}, fmt.Errorf("interpretando resposta estruturada do Claude: %w", err)
	}
	return turn, nil
}

// appendDecision acrescenta um par pergunta/resposta a path (cria o
// arquivo — com um cabeçalho — e a pasta, se necessário), preservando o
// que já estiver lá.
func appendDecision(path, question, answer string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("criando %s: %w", filepath.Dir(path), err)
	}

	var header string
	if _, err := os.Stat(path); os.IsNotExist(err) {
		header = "# Decisões\n\n"
	}

	entry := fmt.Sprintf("%s## Pergunta\n\n%s\n\n**Resposta:**\n\n%s\n\n---\n\n", header, question, answer)

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("gravando %s: %w", path, err)
	}
	defer f.Close()

	if _, err := f.WriteString(entry); err != nil {
		return fmt.Errorf("gravando %s: %w", path, err)
	}
	return nil
}

// interviewLoop conduz uma entrevista estruturada com o Claude Code, a
// partir de initialPrompt: uma pergunta por vez, mostrando progresso
// estimado a cada rodada. A entrevista continua automaticamente — ESC
// no campo de resposta encerra na hora, e um teto de
// maxInterviewQuestions garante término mesmo que o Claude nunca marque
// done=true. opts.JSONSchema é preenchido internamente com
// interviewSchema; os demais campos (AddDirs, PermissionMode) vêm de
// quem chama. Se decisionsPath não for vazio, cada pergunta+resposta é
// gravada ali (appendDecision) assim que respondida, antes mesmo da
// próxima chamada ao Claude — nada se perde numa interrupção. Retorna a
// última Message (para a síntese final continuar a mesma sessão via
// SessionID).
func interviewLoop(initialPrompt string, opts claude.ConverseOptions, decisionsPath string) (*claude.Message, error) {
	opts.JSONSchema = interviewSchema

	msg, err := claude.Converse(initialPrompt, opts)
	if err != nil {
		return nil, err
	}
	turn, err := parseInterviewTurn(msg)
	if err != nil {
		return nil, err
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
			return nil, err
		}
		if escaped {
			aborted = true
			break
		}

		if decisionsPath != "" {
			if err := appendDecision(decisionsPath, turn.Question, answer); err != nil {
				return nil, err
			}
		}

		fmt.Println()
		fmt.Println("Enviando resposta e aguardando a próxima pergunta do Claude...")

		opts.SessionID = msg.SessionID
		msg, err = claude.Converse(answer, opts)
		if err != nil {
			return nil, err
		}
		turn, err = parseInterviewTurn(msg)
		if err != nil {
			return nil, err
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

	return msg, nil
}
