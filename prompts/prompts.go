// Package prompts guarda, como arquivos .md embutidos no binário, o texto
// de instrução de cada prompt enviado ao Claude Code — separado da lógica
// (em cmd/) que monta o conteúdo dinâmico (spec.md, módulos, etc.) e
// preenche cada template.
package prompts

import (
	"embed"
	"fmt"
	"strings"
	"text/template"
)

//go:embed *.md
var files embed.FS

var tmpl = template.Must(template.ParseFS(files, "*.md"))

// Nomes dos arquivos .md embutidos, para uso com Render.
const (
	ForgeMD         = "forge_md.md"
	SpecInterview   = "spec_interview.md"
	SpecFinal       = "spec_final.md"
	DesignInterview = "design_interview.md"
	DesignFinal     = "design_final.md"
	PlanInterview   = "plan_interview.md"
	PlanFinal       = "plan_final.md"
	ImplementModule = "implement_module.md"
	ImplementDetect = "implement_detect_modules.md"
	ImplementOrder  = "implement_order_modules.md"
)

// Render renderiza o template name (um dos arquivos .md embutidos) com data.
func Render(name string, data any) (string, error) {
	var b strings.Builder
	if err := tmpl.ExecuteTemplate(&b, name, data); err != nil {
		return "", fmt.Errorf("renderizando prompt %q: %w", name, err)
	}
	return strings.TrimSpace(b.String()), nil
}
