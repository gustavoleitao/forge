// Package gitlab orquestra o GitLab CLI (glab) como subprocesso. Hoje é
// usado só para verificar se o glab está instalado e autenticado.
package gitlab

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

const binaryName = "glab"

// Available reporta se o binário do GitLab CLI está no PATH.
func Available() bool {
	_, err := exec.LookPath(binaryName)
	return err == nil
}

// AuthStatus reflete o resultado de `glab auth status`.
type AuthStatus struct {
	LoggedIn bool
	// Detail é a primeira linha não vazia da saída de `glab auth status`,
	// útil para exibir contexto (host, usuário) ao usuário.
	Detail string
}

// Auth consulta o estado de autenticação do GitLab CLI para a instância do
// contexto atual. `glab auth status` não tem saída em JSON — o sinal
// confiável é o exit code (0 = autenticado).
func Auth() (*AuthStatus, error) {
	out, err := exec.Command(binaryName, "auth", "status").CombinedOutput()
	detail := summaryLine(string(out))

	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			return nil, fmt.Errorf("executando %q auth status: %w", binaryName, err)
		}
		return &AuthStatus{LoggedIn: false, Detail: detail}, nil
	}

	return &AuthStatus{LoggedIn: true, Detail: detail}, nil
}

// summaryLine extrai a linha mais informativa de `glab auth status`: a que
// menciona "Logged in" (contém host e usuário), ou a primeira linha não
// vazia como fallback.
func summaryLine(s string) string {
	lines := strings.Split(s, "\n")
	first := ""
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if first == "" {
			first = line
		}
		if strings.Contains(line, "Logged in") {
			return strings.TrimPrefix(line, "✓ ")
		}
	}
	return first
}
