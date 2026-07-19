// Package claude orquestra o Claude Code CLI como subprocesso, em vez de
// chamar uma API de IA diretamente. O forge gera o contexto (arquivos de
// spec, prompts) e delega a condução da conversa ao Claude Code já
// instalado no terminal do usuário.
package claude

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const binaryName = "claude"

// Available reporta se o binário do Claude Code está no PATH.
func Available() bool {
	_, err := exec.LookPath(binaryName)
	return err == nil
}

// AuthStatus reflete a saída de `claude auth status --json`.
type AuthStatus struct {
	LoggedIn bool   `json:"loggedIn"`
	Email    string `json:"email"`
}

// Auth consulta o estado de autenticação do Claude Code. Qualquer falha ao
// executar o comando ou interpretar a saída é reportada como erro — cabe ao
// chamador tratar isso como "não autenticado", não como falha fatal.
func Auth() (*AuthStatus, error) {
	out, err := exec.Command(binaryName, "auth", "status", "--json").Output()
	if err != nil {
		// Um exit code != 0 ainda pode vir acompanhado do JSON de status em
		// stdout (ex.: "não autenticado" reportado como falha); nesse caso
		// seguimos e tentamos interpretar `out` normalmente. Só tratamos
		// como erro real quando o comando nem chegou a rodar.
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			return nil, fmt.Errorf("executando %q auth status: %w", binaryName, err)
		}
	}

	var status AuthStatus
	if jsonErr := json.Unmarshal(out, &status); jsonErr != nil {
		return nil, fmt.Errorf("interpretando saída de %q auth status: %w", binaryName, jsonErr)
	}
	return &status, nil
}

// Run invoca `claude` de forma interativa, herdando stdin/stdout/stderr do
// processo atual, para que o usuário converse diretamente com o Claude Code.
func Run(args ...string) error {
	if !Available() {
		return fmt.Errorf("binário %q não encontrado no PATH — instale o Claude Code (https://claude.com/claude-code) antes de usar o forge", binaryName)
	}

	cmd := exec.Command(binaryName, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// RunWithPrompt inicia o Claude Code já com um prompt inicial, tipicamente
// referenciando os arquivos de spec que o forge acabou de gerar.
func RunWithPrompt(prompt string) error {
	return Run(prompt)
}

// Generate roda `claude -p` em modo não-interativo, sem continuidade de
// sessão e sem saída estruturada, retornando só o texto de resposta. É
// um atalho para uma Converse() de uma chamada só.
func Generate(prompt string) (string, error) {
	msg, err := Converse(prompt, "", "")
	if err != nil {
		return "", err
	}
	return msg.Text, nil
}

// Message é o resultado de uma chamada não-interativa ao Claude Code.
type Message struct {
	Text      string
	SessionID string
	// Structured é a saída estruturada (resp.structured_output), presente
	// só quando um jsonSchema foi passado a Converse.
	Structured json.RawMessage
}

// Converse envia prompt ao Claude Code via `claude -p --output-format
// json`, enviando o prompt via stdin (evita limites de tamanho de
// argumento de linha de comando). Se sessionID não for vazio, continua
// essa conversa (--resume); caso contrário, inicia uma nova. Se
// jsonSchema não for vazio, pede saída estruturada validada por esse
// schema (via --json-schema), disponível em Message.Structured.
func Converse(prompt, sessionID, jsonSchema string) (*Message, error) {
	args := []string{"-p", "--output-format", "json"}
	if sessionID != "" {
		args = append(args, "--resume", sessionID)
	}
	if jsonSchema != "" {
		args = append(args, "--json-schema", jsonSchema)
	}

	cmd := exec.Command(binaryName, args...)
	cmd.Stdin = strings.NewReader(prompt)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("conversando via %q: %w (%s)", binaryName, err, strings.TrimSpace(stderr.String()))
	}

	var resp struct {
		Result           string          `json:"result"`
		SessionID        string          `json:"session_id"`
		IsError          bool            `json:"is_error"`
		StructuredOutput json.RawMessage `json:"structured_output"`
	}
	if err := json.Unmarshal(out, &resp); err != nil {
		return nil, fmt.Errorf("interpretando resposta de %q: %w", binaryName, err)
	}
	if resp.IsError {
		return nil, fmt.Errorf("%q retornou erro: %s", binaryName, resp.Result)
	}

	return &Message{
		Text:       strings.TrimSpace(resp.Result),
		SessionID:  resp.SessionID,
		Structured: resp.StructuredOutput,
	}, nil
}
