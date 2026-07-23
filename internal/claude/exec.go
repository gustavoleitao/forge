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
	return RunIn("", args...)
}

// RunIn é como Run, mas roda claude com dir como diretório de trabalho do
// processo — usado para rodar uma sessão interativa dentro do clone de um
// módulo, em vez do diretório atual do forge. dir vazio equivale a Run.
func RunIn(dir string, args ...string) error {
	if !Available() {
		return fmt.Errorf("binário %q não encontrado no PATH — instale o Claude Code (https://claude.com/claude-code) antes de usar o forge", binaryName)
	}

	cmd := exec.Command(binaryName, args...)
	cmd.Dir = dir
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
	msg, err := Converse(prompt, ConverseOptions{})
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
	// só quando um JSONSchema foi passado a Converse.
	Structured json.RawMessage
}

// ConverseOptions controla uma chamada a Converse.
type ConverseOptions struct {
	// SessionID, se não vazio, continua essa conversa (--resume) em vez
	// de iniciar uma nova.
	SessionID string
	// JSONSchema, se não vazio, pede saída estruturada validada por esse
	// schema (--json-schema), disponível em Message.Structured.
	JSONSchema string
	// AddDirs concede acesso de ferramentas a diretórios adicionais
	// (--add-dir, repetível) — ex.: repositórios de módulos em pastas
	// irmãs, fora do diretório atual.
	AddDirs []string
	// PermissionMode define o modo de permissão da sessão
	// (--permission-mode; ex.: "plan" para exploração só-leitura,
	// "acceptEdits" para aplicar edições sem confirmação interativa).
	// Vazio usa o padrão do Claude Code.
	PermissionMode string
	// Dir é o diretório de trabalho do processo claude — ex.: o clone de
	// um módulo, quando a sessão precisa editar arquivos ali em vez de no
	// diretório atual do forge. Vazio usa o cwd atual do processo forge.
	Dir string
}

// Converse envia prompt ao Claude Code via `claude -p --output-format
// json`, enviando o prompt via stdin (evita limites de tamanho de
// argumento de linha de comando). Ver ConverseOptions para os
// comportamentos configuráveis.
func Converse(prompt string, opts ConverseOptions) (*Message, error) {
	args := []string{"-p", "--output-format", "json"}
	if opts.SessionID != "" {
		args = append(args, "--resume", opts.SessionID)
	}
	if opts.JSONSchema != "" {
		args = append(args, "--json-schema", opts.JSONSchema)
	}
	for _, dir := range opts.AddDirs {
		args = append(args, "--add-dir", dir)
	}
	if opts.PermissionMode != "" {
		args = append(args, "--permission-mode", opts.PermissionMode)
	}

	cmd := exec.Command(binaryName, args...)
	cmd.Dir = opts.Dir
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
