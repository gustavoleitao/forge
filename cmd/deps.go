package cmd

import (
	"fmt"

	"github.com/gustavoleitao/forge/internal/claude"
	"github.com/gustavoleitao/forge/internal/gitlab"
)

// depCheck é o resultado da verificação de uma dependência externa do forge.
type depCheck struct {
	name     string
	required bool
	ok       bool
	detail   string
	hint     string
}

// checkClaude verifica se o Claude Code está instalado e autenticado.
// É sempre obrigatório: é quem conduz a conversa de especificação.
func checkClaude() depCheck {
	d := depCheck{name: "Claude Code", required: true}

	if !claude.Available() {
		d.hint = "instale em https://claude.com/claude-code"
		return d
	}

	status, err := claude.Auth()
	if err != nil || !status.LoggedIn {
		d.hint = "rode `claude auth login`"
		return d
	}

	d.ok = true
	d.detail = fmt.Sprintf("autenticado como %s", status.Email)
	return d
}

// checkGitLab verifica se o GitLab CLI está instalado e autenticado.
// É opcional: só será necessário se o usuário optar por publicar as specs
// como issues do GitLab (configurável em uma versão futura do forge init).
func checkGitLab() depCheck {
	d := depCheck{name: "GitLab CLI (glab)", required: false}

	if !gitlab.Available() {
		d.hint = "opcional — necessário apenas para publicar specs como issues do GitLab; instale com `brew install glab`"
		return d
	}

	status, err := gitlab.Auth()
	if err != nil || !status.LoggedIn {
		d.hint = "opcional — necessário apenas para publicar specs como issues do GitLab; rode `glab auth login`"
		return d
	}

	d.ok = true
	d.detail = status.Detail
	return d
}

// printDepCheck imprime o resultado de uma verificação de dependência.
// Dependências obrigatórias ausentes usam ✗; opcionais usam ○.
func printDepCheck(d depCheck) {
	if d.ok {
		fmt.Printf("  ✓ %s (%s)\n", d.name, d.detail)
		return
	}

	symbol := "○"
	if d.required {
		symbol = "✗"
	}
	fmt.Printf("  %s %s — %s\n", symbol, d.name, d.hint)
}
