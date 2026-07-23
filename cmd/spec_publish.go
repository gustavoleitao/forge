package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/gustavoleitao/forge/internal/config"
	"github.com/gustavoleitao/forge/internal/gitlab"
)

var specPublishCmd = &cobra.Command{
	Use:   "publish <slug>",
	Short: "Publica a especificação como issue no projeto GitLab configurado (forge init)",
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return fmt.Errorf("informe o slug da especificação: forge spec publish <slug>")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		slug := slugify(args[0])
		if slug == "" {
			return fmt.Errorf("slug inválido: %q — use letras, números e hífen", args[0])
		}

		specBytes, err := os.ReadFile(specFilePath(slug))
		if err != nil {
			return fmt.Errorf("%s não encontrado — rode `forge spec create %s` primeiro", specFilePath(slug), slug)
		}

		designBytes, readErr := os.ReadFile(designFilePath(slug))
		if readErr != nil {
			designBytes = nil
			fmt.Println("(design.md ainda não existe — a issue vai sair só com a especificação de negócio.)")
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if cfg == nil || cfg.GitLab == nil || cfg.GitLab.Project == "" {
			return fmt.Errorf("nenhum projeto GitLab configurado para publicar specs — rode `forge init` para configurar")
		}

		fmt.Println("Verificando dependências...")
		gitlabCheck := checkGitLab()
		printDepCheck(gitlabCheck)
		if !gitlabCheck.ok {
			return fmt.Errorf("GitLab CLI (glab) é obrigatório para o forge spec publish — %s", gitlabCheck.hint)
		}

		fmt.Println()

		title, body := buildIssueContent(string(specBytes), string(designBytes), slug)

		ref, err := loadSpecGitLabRef(slug)
		if err != nil {
			return err
		}

		var issue *gitlab.Issue
		if ref != nil {
			fmt.Printf("Atualizando issue existente (#%d)...\n", ref.IssueIID)
			issue, err = gitlab.UpdateIssue(cfg.GitLab.Project, ref.IssueIID, title, body)
			if err != nil {
				return err
			}
			if issue.URL == "" {
				issue.URL = ref.URL
			}
		} else {
			fmt.Println("Criando issue...")
			issue, err = gitlab.CreateIssue(cfg.GitLab.Project, title, body)
			if err != nil {
				return err
			}
		}

		if err := saveSpecGitLabRef(slug, &specGitLabRef{
			IssueIID: issue.IID,
			URL:      issue.URL,
			Project:  cfg.GitLab.Project,
		}); err != nil {
			return err
		}

		fmt.Printf("Especificação publicada: %s\n", issue.URL)
		return nil
	},
}

// buildIssueContent monta o título e o corpo da issue a partir do
// spec.md e (se existir) do design.md: o título é a primeira linha do
// spec.md (o "# <nome>"), e o corpo é o spec.md por inteiro seguido, se
// houver design, de uma seção "## Especificação técnica" com o design.md
// (sem o H1 próprio dele, pra não duplicar título dentro da issue).
func buildIssueContent(specContent, designContent, slug string) (title, body string) {
	body = strings.TrimSpace(specContent)

	title = slug
	if firstLine, _, _ := strings.Cut(body, "\n"); strings.HasPrefix(firstLine, "#") {
		title = strings.TrimSpace(strings.TrimPrefix(firstLine, "#"))
	}

	if designContent != "" {
		design := strings.TrimSpace(designContent)
		if _, rest, ok := strings.Cut(design, "\n"); ok && strings.HasPrefix(design, "#") {
			design = strings.TrimSpace(rest)
		}
		body += "\n\n## Especificação técnica\n\n" + design
	}

	return title, body
}

// specGitLabRef guarda a referência da issue GitLab já publicada para uma
// spec, permitindo que `forge spec publish` seja idempotente: rodar de
// novo atualiza a mesma issue em vez de criar outra.
type specGitLabRef struct {
	IssueIID int    `yaml:"issue_iid"`
	URL      string `yaml:"url"`
	Project  string `yaml:"project"`
}

// specGitLabRefFilePath retorna o caminho de specs/<slug>/gitlab.yaml.
func specGitLabRefFilePath(slug string) string {
	return filepath.Join("specs", slug, "gitlab.yaml")
}

// loadSpecGitLabRef lê specs/<slug>/gitlab.yaml. Retorna (nil, nil) se a
// spec ainda não foi publicada.
func loadSpecGitLabRef(slug string) (*specGitLabRef, error) {
	data, err := os.ReadFile(specGitLabRefFilePath(slug))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lendo %s: %w", specGitLabRefFilePath(slug), err)
	}

	var ref specGitLabRef
	if err := yaml.Unmarshal(data, &ref); err != nil {
		return nil, fmt.Errorf("interpretando %s: %w", specGitLabRefFilePath(slug), err)
	}
	return &ref, nil
}

// saveSpecGitLabRef grava ref em specs/<slug>/gitlab.yaml.
func saveSpecGitLabRef(slug string, ref *specGitLabRef) error {
	path := specGitLabRefFilePath(slug)

	data, err := yaml.Marshal(ref)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("escrevendo %s: %w", path, err)
	}
	return nil
}

func init() {
	specCmd.AddCommand(specPublishCmd)
}
