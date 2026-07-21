package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/gustavoleitao/forge/internal/claude"
	"github.com/gustavoleitao/forge/internal/config"
)

var specDesignCmd = &cobra.Command{
	Use:   "design <slug>",
	Short: "Produz o design técnico (design.md: contratos, APIs, mensagens) de uma especificação, via entrevista com o responsável técnico",
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return fmt.Errorf("informe o slug da especificação: forge spec design <slug>")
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

		priorDecisions, readDecErr := os.ReadFile(designDecisionsFilePath(slug))
		if readDecErr != nil {
			priorDecisions = nil
		}

		existingOutputs := false
		if _, err := os.Stat(designFilePath(slug)); err == nil {
			existingOutputs = true
		}
		if existingOutputs {
			fmt.Printf("%s já existe.\n", designFilePath(slug))
			if len(priorDecisions) > 0 {
				fmt.Println("Decisões de uma sessão anterior serão usadas como contexto — o Claude só vai perguntar o que ainda faltar.")
			}
			cont, err := promptConfirm("Continuar e atualizar?")
			if err != nil {
				return err
			}
			if !cont {
				return fmt.Errorf("operação cancelada")
			}
		} else if len(priorDecisions) > 0 {
			fmt.Println("Retomando a partir de decisões de uma sessão anterior (interrompida antes de gerar design.md).")
		}

		fmt.Println("Verificando dependências...")

		claudeCheck := checkClaude()
		printDepCheck(claudeCheck)
		if !claudeCheck.ok {
			return fmt.Errorf("Claude Code é obrigatório para o forge spec design — %s", claudeCheck.hint)
		}

		fmt.Println()

		forgeMD, readErr := os.ReadFile("FORGE.md")
		if readErr != nil {
			fmt.Println("(FORGE.md não encontrado — a entrevista vai seguir sem esse contexto extra.)")
			forgeMD = nil
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if cfg == nil {
			cfg = &config.Config{}
		}

		dirs, err := ensureModuleClones(cfg.Modules)
		if err != nil {
			return err
		}

		opts := claude.ConverseOptions{AddDirs: dirs, PermissionMode: "plan"}

		fmt.Println("Conversando com o Claude Code para levantar o desenho técnico...")

		prompt := buildDesignInterviewPrompt(string(specBytes), string(forgeMD), cfg.Modules, string(priorDecisions))
		msg, err := interviewLoop(prompt, opts, designDecisionsFilePath(slug))
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println("Escrevendo o design técnico...")

		finalOpts := opts
		finalOpts.SessionID = msg.SessionID
		final, err := claude.Converse(finalDesignPrompt, finalOpts)
		if err != nil {
			return err
		}
		body := stripMarkdownFence(final.Text)

		path, err := writeDesignFile(slug, body)
		if err != nil {
			return err
		}
		fmt.Printf("Design técnico salvo em %s\n", path)
		fmt.Printf("Decisões da entrevista salvas em %s\n", designDecisionsFilePath(slug))

		return nil
	},
}

const finalDesignPrompt = `Com base em toda a conversa e na exploração do código acima, escreva o
corpo de um design.md: o design técnico, organizado em uma seção por
serviço/módulo AFETADO (só os que realmente precisam mudar — não liste
módulos irrelevantes), incluindo, se for o caso, a sugestão de criar um
serviço NOVO (quando nenhum serviço existente for o lugar certo para a
mudança). Fique no nível de MACRO-DECISÕES e CONTRATOS — nunca em
implementação interna:

- Indique de forma macro as alterações a serem feitas, por serviço.
- Para cada contrato EXTERNO afetado, descreva a interface de forma
  concreta:
  - API REST: endpoint (rota + método), parâmetros, e o corpo (body) de
    requisição/resposta.
  - Mensageria (fila/tópico): fila ou tópico, routing key (se aplicável),
    e o formato da mensagem.
  - gRPC: o serviço e o schema das mensagens (request/response).
  - Frontend: se a mudança for só de interface/interação, sem nenhum
    contrato de API novo ou alterado, NÃO invente um — descreva o
    comportamento do ponto de vista do usuário (o que aparece, o que
    muda, em qual tela/fluxo), nunca em termos de componentes, arquivos
    ou rotas de código.
- Se um serviço/módulo afetado não tiver nenhum contrato técnico
  explícito para descrever (ex.: mudança puramente visual, sem
  API/mensagem nova ou alterada), OMITA os subitens de contrato para
  ele — não force a invenção de um contrato só para preencher a seção.
  Uma seção pode conter só a alteração macro, sem nenhum contrato, se for
  esse o caso.
- NUNCA mencione, para nenhum serviço (frontend incluso): nomes de
  arquivo, pasta, componente, página, rota de código, classe,
  função/método, hook, variável, ou qualquer trecho de código — isso é
  assunto do plan.md (gerado depois, por ` + "`forge spec plan`" + `). O
  design.md é só a interface externa e as decisões de contrato que um
  desenvolvedor precisa saber antes de abrir o código.

Não repita um título de nível 1 nem a especificação de negócio — isso já
está em outro arquivo. Responda APENAS com o conteúdo Markdown do corpo
— sem nenhum texto antes ou depois.`

// buildDesignInterviewPrompt monta o prompt inicial da entrevista
// técnica: a especificação de negócio já respondida, o contexto do
// FORGE.md, e os módulos disponíveis para exploração (via as
// ferramentas de leitura concedidas pelo --add-dir). priorDecisions, se
// não vazio, são decisões já registradas numa sessão anterior
// (specs/<slug>/design-decisions.md) — instrui o Claude a avaliar se
// elas já bastam antes de fazer qualquer pergunta nova.
func buildDesignInterviewPrompt(specContent, forgeMD string, modules []config.Module, priorDecisions string) string {
	var b strings.Builder

	b.WriteString("Você vai conduzir uma entrevista técnica curta com o responsável técnico\n")
	b.WriteString("para levantar o DESENHO DE IMPLEMENTAÇÃO da especificação de negócio\n")
	b.WriteString("abaixo — no espírito do \"plan mode\": explore o código real dos módulos\n")
	b.WriteString("disponíveis antes e durante a entrevista, para embasar suas perguntas em\n")
	b.WriteString("informações reais do sistema (arquivos, endpoints, classes, convenções),\n")
	b.WriteString("em vez de perguntas genéricas.\n\n")

	b.WriteString("Regras importantes:\n")
	b.WriteString("- Você tem ferramentas de leitura (Read/Glob/Grep, sem escrita) nos\n")
	b.WriteString("  módulos listados abaixo, cada um numa pasta irmã do diretório atual.\n")
	b.WriteString("  Use-as para investigar antes de perguntar.\n")
	b.WriteString("- A especificação de negócio abaixo já está respondida — não repita\n")
	b.WriteString("  perguntas de negócio. Vá direto ao TÉCNICO: quais serviços são\n")
	b.WriteString("  afetados, APIs, contratos de dados, mensagens/eventos, interfaces,\n")
	b.WriteString("  pontos de integração, casos de borda técnicos. NÃO pergunte sobre\n")
	b.WriteString("  arquivos, classes, componentes ou métodos específicos a alterar —\n")
	b.WriteString("  isso é assunto de uma etapa posterior (plan), não deste design.\n")
	b.WriteString("- Sempre que possível, formule a pergunta com opções explícitas (ex.:\n")
	b.WriteString("  \"A) ...  B) ...  C) outra abordagem\"), incluindo sempre uma opção\n")
	b.WriteString("  \"Claude decide\" (deixar a critério do Claude, sem detalhar) — em vez\n")
	b.WriteString("  de perguntas totalmente abertas. Facilita uma resposta rápida do\n")
	b.WriteString("  responsável técnico. Só deixe a pergunta aberta quando não houver um\n")
	b.WriteString("  conjunto razoável de opções para oferecer.\n")
	b.WriteString("- Faça UMA pergunta de cada vez, esperando a resposta antes da próxima.\n")
	b.WriteString("- Em cada rodada, estime quantas perguntas ainda faltam depois dessa\n")
	b.WriteString("  (pode mudar conforme as respostas).\n")
	b.WriteString("- NÃO persiga detalhamento perfeito: depois de cobrir o essencial por\n")
	b.WriteString("  serviço afetado, prefira concluir a marcar done=true em vez de fazer\n")
	b.WriteString("  mais uma pergunta.\n")
	b.WriteString("- Se, pela exploração ou pelas respostas, nenhum serviço existente for o\n")
	b.WriteString("  lugar certo para alguma parte da mudança, considere e pergunte sobre a\n")
	b.WriteString("  possibilidade de criar um serviço NOVO — não assuma que a mudança tem\n")
	b.WriteString("  que caber nos módulos já existentes.\n\n")

	if priorDecisions != "" {
		b.WriteString("Decisões já registradas numa sessão anterior:\n\n")
		b.WriteString(priorDecisions)
		b.WriteString("\n\nSe essas decisões já cobrem tudo que é necessário para escrever o\n")
		b.WriteString("design, responda done=true imediatamente, sem perguntar nada. Caso\n")
		b.WriteString("contrário, pergunte SOMENTE sobre o que ainda estiver faltando ou\n")
		b.WriteString("pouco claro — não repita perguntas já respondidas acima.\n\n")
	}

	if len(modules) > 0 {
		b.WriteString("Módulos disponíveis para exploração:\n")
		for _, m := range modules {
			fmt.Fprintf(&b, "- %s (../%s)\n", m.Name, m.Name)
		}
		b.WriteString("\n")
	}

	if forgeMD != "" {
		b.WriteString("Contexto do sistema (FORGE.md):\n\n")
		b.WriteString(forgeMD)
		b.WriteString("\n\n")
	}

	b.WriteString("Especificação de negócio já criada (spec.md):\n\n")
	b.WriteString(specContent)
	b.WriteString("\n\nExplore o que for necessário e faça a primeira pergunta técnica agora.")

	return b.String()
}

// designFilePath retorna o caminho de specs/<slug>/design.md.
func designFilePath(slug string) string {
	return filepath.Join("specs", slug, "design.md")
}

// designDecisionsFilePath retorna o caminho de
// specs/<slug>/design-decisions.md.
func designDecisionsFilePath(slug string) string {
	return filepath.Join("specs", slug, "design-decisions.md")
}

// writeDesignFile grava o design técnico em specs/<slug>/design.md.
// Assume que a ausência do arquivo já foi checada antes (ver checagem
// no início do RunE).
func writeDesignFile(slug, body string) (string, error) {
	designPath := designFilePath(slug)

	if err := os.MkdirAll(filepath.Dir(designPath), 0o755); err != nil {
		return "", fmt.Errorf("criando %s: %w", filepath.Dir(designPath), err)
	}

	header := fmt.Sprintf("# Design técnico — %s\n\n**Criado em:** %s\n**Baseado em:** `%s`\n\n",
		slug, time.Now().UTC().Format("2006-01-02"), specFilePath(slug))

	if err := os.WriteFile(designPath, []byte(header+body+"\n"), 0o644); err != nil {
		return "", fmt.Errorf("escrevendo %s: %w", designPath, err)
	}

	return designPath, nil
}

func init() {
	specCmd.AddCommand(specDesignCmd)
}
