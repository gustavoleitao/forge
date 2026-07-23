// Package gitlab orquestra o GitLab CLI (glab) como subprocesso. Hoje é
// usado só para verificar se o glab está instalado e autenticado.
package gitlab

import (
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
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

// Issue é o resultado de criar/atualizar uma issue via `glab`.
type Issue struct {
	IID int
	URL string
}

// issueURLPattern extrai a URL de uma issue GitLab (.../-/issues/<iid>) de
// qualquer texto — usado para achar a URL da issue criada/atualizada na
// saída de `glab issue create`/`glab issue update`.
var issueURLPattern = regexp.MustCompile(`https?://\S+/-/issues/(\d+)`)

// CreateIssue cria uma issue em project (formato OWNER/REPO ou
// GRUPO/SUBGRUPO/REPO) com o título e descrição dados, via `glab issue
// create`. --yes evita o prompt de confirmação interativo do glab, já que
// o forge roda isso de forma não-interativa.
func CreateIssue(project, title, description string) (*Issue, error) {
	out, err := exec.Command(binaryName, "issue", "create",
		"-R", project,
		"-t", title,
		"-d", description,
		"--yes",
	).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("criando issue em %q: %w\n%s", project, err, out)
	}

	issue, err := parseIssueOutput(string(out))
	if err != nil {
		return nil, fmt.Errorf("criando issue em %q: %w", project, err)
	}
	return issue, nil
}

// UpdateIssue atualiza título e descrição da issue iid em project, via
// `glab issue update`.
func UpdateIssue(project string, iid int, title, description string) (*Issue, error) {
	out, err := exec.Command(binaryName, "issue", "update", strconv.Itoa(iid),
		"-R", project,
		"-t", title,
		"-d", description,
	).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("atualizando issue #%d em %q: %w\n%s", iid, project, err, out)
	}

	issue, parseErr := parseIssueOutput(string(out))
	if parseErr != nil {
		// glab issue update pode não reimprimir a URL — cai no que já
		// sabemos (iid/project) em vez de falhar a operação, que já
		// teve sucesso (exit code 0).
		return &Issue{IID: iid, URL: ""}, nil
	}
	return issue, nil
}

// parseIssueOutput acha a URL/IID de uma issue na saída de um comando
// glab.
func parseIssueOutput(out string) (*Issue, error) {
	match := issueURLPattern.FindStringSubmatch(out)
	if match == nil {
		return nil, fmt.Errorf("não encontrei a URL da issue na saída do glab:\n%s", out)
	}

	iid, err := strconv.Atoi(match[1])
	if err != nil {
		return nil, fmt.Errorf("lendo IID da issue a partir de %q: %w", match[0], err)
	}

	return &Issue{IID: iid, URL: match[0]}, nil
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
