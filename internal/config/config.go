// Package config persiste o estado do forge para o projeto atual em
// ./.forge/config.yaml.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	dirName  = ".forge"
	fileName = "config.yaml"
)

type Config struct {
	InitializedAt string        `yaml:"initialized_at,omitempty"`
	Modules       []Module      `yaml:"modules,omitempty"`
	GitLab        *GitLabConfig `yaml:"gitlab,omitempty"`
}

// Module é um dos módulos que compõem o sistema, cada um em seu próprio
// repositório.
type Module struct {
	Name string `yaml:"name"`
	SSH  string `yaml:"ssh"`
}

// GitLabConfig guarda o projeto GitLab para onde specs são publicadas como
// issue (forge spec publish). Um board de GRUPO agrega automaticamente as
// issues de todos os projetos daquele grupo — então um único projeto fixo
// aqui já cobre tanto board de projeto quanto de grupo, sem precisar de um
// campo separado de "tipo de alvo".
type GitLabConfig struct {
	// Project é o caminho do projeto GitLab, ex.: "meu-grupo/specs" ou
	// "meu-grupo/subgrupo/specs".
	Project string `yaml:"project"`
}

// UpsertModule adiciona m, ou substitui um módulo existente com o mesmo
// nome (comparação sem diferenciar maiúsculas/minúsculas).
func (c *Config) UpsertModule(m Module) {
	for i, existing := range c.Modules {
		if strings.EqualFold(existing.Name, m.Name) {
			c.Modules[i] = m
			return
		}
	}
	c.Modules = append(c.Modules, m)
}

// Save grava cfg em ./.forge/config.yaml, criando o diretório se necessário.
func Save(cfg *Config) error {
	if err := os.MkdirAll(dirName, 0o755); err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dirName, fileName), data, 0o644)
}

// Load lê ./.forge/config.yaml. Retorna (nil, nil) se o arquivo ainda não
// existir — é o estado normal de um diretório onde o forge nunca rodou.
func Load() (*Config, error) {
	data, err := os.ReadFile(filepath.Join(dirName, fileName))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lendo %s: %w", filepath.Join(dirName, fileName), err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("interpretando %s: %w", filepath.Join(dirName, fileName), err)
	}
	return &cfg, nil
}
