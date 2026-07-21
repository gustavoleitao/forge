package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gustavoleitao/forge/internal/claude"
	"github.com/gustavoleitao/forge/internal/config"
)

const forgeMDGenerationInstructions = `Você vai gerar o conteúdo de um arquivo FORGE.md: o contexto arquitetural
global de um sistema composto pelos módulos abaixo. Ele será a ÚNICA fonte
usada depois para planejar novas especificações do sistema — capture o que
há de mais importante em cada CLAUDE.md/AGENTS.md fornecido: uma descrição
do módulo, seu funcionamento, e aspectos relevantes para quem for planejar
mudanças no sistema (convenções, tecnologias, integrações, etc.).

Estruture a resposta com uma seção por módulo. Responda APENAS com o
conteúdo Markdown do FORGE.md — sem nenhum texto antes ou depois.`

// ensureModuleClones garante que cada módulo em modules está clonado na
// pasta irmã do diretório atual (../<nome>), clonando via SSH os que
// ainda não existirem localmente. Retorna os caminhos locais, na mesma
// ordem de modules.
func ensureModuleClones(modules []config.Module) ([]string, error) {
	dirs := make([]string, 0, len(modules))
	for _, m := range modules {
		dir := filepath.Join("..", m.Name)

		if _, err := os.Stat(dir); os.IsNotExist(err) {
			fmt.Printf("Clonando módulo %q em %s...\n", m.Name, dir)
			if err := gitCloneSSH(m.SSH, dir); err != nil {
				return nil, err
			}
		}

		dirs = append(dirs, dir)
	}
	return dirs, nil
}

// generateForgeMD clona (se necessário) cada módulo de cfg na pasta irmã
// do diretório atual, lê o CLAUDE.md/AGENTS.md de cada um, e usa o Claude
// Code para sintetizar ./FORGE.md a partir deles.
func generateForgeMD(cfg *config.Config) error {
	dirs, err := ensureModuleClones(cfg.Modules)
	if err != nil {
		return err
	}

	var prompt strings.Builder
	prompt.WriteString(forgeMDGenerationInstructions)
	prompt.WriteString("\n\n")

	for i, m := range cfg.Modules {
		content, sourceFile, err := readModuleContext(dirs[i])
		if err != nil {
			return err
		}

		fmt.Fprintf(&prompt, "## Módulo: %s\n\nRepositório SSH: %s\nFonte: %s\n\n%s\n\n---\n\n",
			m.Name, m.SSH, sourceFile, content)
	}

	fmt.Println("Gerando FORGE.md com o Claude Code (pode levar um instante)...")
	generated, err := claude.Generate(prompt.String())
	if err != nil {
		return err
	}
	generated = stripMarkdownFence(generated)

	if err := os.WriteFile("FORGE.md", []byte(generated), 0o644); err != nil {
		return fmt.Errorf("escrevendo FORGE.md: %w", err)
	}
	return nil
}

// readModuleContext lê o CLAUDE.md (ou, na ausência dele, AGENTS.md) de
// dir. Erro claro se nenhum dos dois existir — condição fatal, sem essa
// fonte não é possível gerar o FORGE.md.
func readModuleContext(dir string) (content, sourceFile string, err error) {
	for _, name := range []string{"CLAUDE.md", "AGENTS.md"} {
		data, readErr := os.ReadFile(filepath.Join(dir, name))
		if readErr == nil {
			return string(data), name, nil
		}
		if !os.IsNotExist(readErr) {
			return "", "", fmt.Errorf("lendo %s: %w", name, readErr)
		}
	}
	return "", "", fmt.Errorf("módulo em %q não tem CLAUDE.md nem AGENTS.md — não é possível gerar o FORGE.md sem essa fonte", dir)
}

// stripMarkdownFence remove um bloco de código ```markdown ... ``` (ou
// ``` ... ```) que eventualmente envolva a resposta inteira, apesar da
// instrução para não incluir nada além do conteúdo — comportamento comum
// de LLMs ao devolver Markdown.
func stripMarkdownFence(s string) string {
	s = strings.TrimSpace(s)

	lines := strings.Split(s, "\n")
	if len(lines) < 2 {
		return s
	}
	if !strings.HasPrefix(lines[0], "```") {
		return s
	}
	if strings.TrimSpace(lines[len(lines)-1]) != "```" {
		return s
	}

	return strings.TrimSpace(strings.Join(lines[1:len(lines)-1], "\n"))
}
