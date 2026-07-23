package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/gustavoleitao/forge/internal/config"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Prepara o diretório atual para operar com o forge",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Verificando dependências...")

		claudeCheck := checkClaude()
		printDepCheck(claudeCheck)

		gitlabCheck := checkGitLab()
		printDepCheck(gitlabCheck)

		if !claudeCheck.ok {
			return fmt.Errorf("Claude Code é obrigatório para o forge — %s", claudeCheck.hint)
		}

		fmt.Println()

		if !isGitRepo(".") {
			dirName, err := promptText("Nome do diretório que será criado")
			if err != nil {
				return err
			}

			sshURL, err := promptText("Endereço SSH do repositório (ex.: git@gitlab.com:grupo/projeto.git)")
			if err != nil {
				return err
			}

			if _, err := os.Stat(dirName); err == nil {
				return fmt.Errorf("já existe um diretório chamado %q", dirName)
			}

			if err := gitCloneSSH(sshURL, dirName); err != nil {
				return err
			}

			if err := os.Chdir(dirName); err != nil {
				return fmt.Errorf("entrando em %q: %w", dirName, err)
			}

			fmt.Printf("Repositório clonado em ./%s\n", dirName)
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if cfg == nil {
			cfg = &config.Config{}
		}
		cfg.InitializedAt = time.Now().UTC().Format(time.RFC3339)

		if err := configureGitLabTarget(cfg); err != nil {
			return err
		}

		_, statErr := os.Stat("FORGE.md")
		forgeMDExists := statErr == nil

		runWizard := true
		if forgeMDExists {
			fmt.Println("FORGE.md já existe.")
			if len(cfg.Modules) > 0 {
				names := make([]string, len(cfg.Modules))
				for i, m := range cfg.Modules {
					names[i] = m.Name
				}
				fmt.Printf("Módulos registrados: %s\n", strings.Join(names, ", "))
			}

			runWizard, err = promptConfirm("Quer adicionar/atualizar módulos e regerar o FORGE.md agora?")
			if err != nil {
				return err
			}
		}

		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("salvando configuração: %w", err)
		}

		if !runWizard {
			fmt.Println("Nada alterado.")
			return nil
		}

		fmt.Println("Para montar o FORGE.md, precisamos saber todos os módulos que compõem este sistema e o endereço SSH do repositório de cada um.")
		fmt.Println()

		for {
			name, err := promptText("Nome do módulo")
			if err != nil {
				return err
			}

			ssh, err := promptText("Endereço SSH do módulo (ex.: git@gitlab.com:grupo/projeto.git)")
			if err != nil {
				return err
			}

			cfg.UpsertModule(config.Module{Name: name, SSH: ssh})
			if err := config.Save(cfg); err != nil {
				return err
			}
			fmt.Printf("✓ Módulo %q adicionado\n", name)

			again, err := promptConfirm("Adicionar outro módulo?")
			if err != nil {
				return err
			}
			if !again {
				break
			}
		}

		if err := generateForgeMD(cfg); err != nil {
			return err
		}

		fmt.Println("FORGE.md pronto.")
		return nil
	},
}

// configureGitLabTarget pergunta (ou confirma a atualização d)o projeto
// GitLab para onde `forge spec publish` vai publicar specs como issue.
// Roda sempre, independente do restante do wizard de módulos/FORGE.md —
// reconfigurar o alvo do GitLab não deveria forçar a regeneração do
// FORGE.md.
func configureGitLabTarget(cfg *config.Config) error {
	configure := cfg.GitLab == nil
	if cfg.GitLab != nil {
		fmt.Printf("Projeto GitLab configurado para publicar specs: %s\n", cfg.GitLab.Project)
		var err error
		configure, err = promptConfirm("Quer alterar o projeto GitLab configurado para publicar specs como issues?")
		if err != nil {
			return err
		}
	}

	if !configure {
		return nil
	}

	project, err := promptGitLabProject("Projeto GitLab para publicar specs como issues (ex.: grupo/projeto)")
	if err != nil {
		return err
	}

	cfg.GitLab = &config.GitLabConfig{Project: project}
	return config.Save(cfg)
}

// isGitRepo reporta se dir está dentro de uma árvore de trabalho git.
func isGitRepo(dir string) bool {
	return exec.Command("git", "-C", dir, "rev-parse", "--is-inside-work-tree").Run() == nil
}

// gitCloneSSH roda `git clone <sshURL> <dir>`.
func gitCloneSSH(sshURL, dir string) error {
	cmd := exec.Command("git", "clone", sshURL, dir)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("clonando %q: %w", sshURL, err)
	}
	return nil
}

func init() {
	rootCmd.AddCommand(initCmd)
}
