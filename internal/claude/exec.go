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

// Generate roda `claude -p` em modo não-interativo, enviando prompt via
// stdin (evita limites de tamanho de argumento de linha de comando), e
// retorna o texto de resposta.
func Generate(prompt string) (string, error) {
	cmd := exec.Command(binaryName, "-p")
	cmd.Stdin = strings.NewReader(prompt)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("gerando conteúdo via %q: %w (%s)", binaryName, err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}
