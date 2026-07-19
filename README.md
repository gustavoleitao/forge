# forge

`forge` é um CLI que conduz a criação de especificações de sistema seguindo
a metodologia **SDD (Spec-Driven Development)**, com apoio de IA.

Em vez de embutir sua própria integração com um modelo, o `forge` orquestra o
**[Claude Code](https://claude.com/claude-code)**, já instalado no seu
terminal: ele lê o `CLAUDE.md`/`AGENTS.md` de cada módulo do sistema e usa o
Claude Code para sintetizar o contexto arquitetural global (`FORGE.md`). Em
iterações futuras, esse mesmo `FORGE.md` vai ser a base para conduzir a
criação de especificações.

## Pré-requisitos

- [Claude Code](https://claude.com/claude-code) instalado e disponível no `PATH` (`claude`) — obrigatório.
- [GitLab CLI](https://gitlab.com/gitlab-org/cli) (`glab`), instalado e autenticado (`glab auth login`) — opcional (usado hoje só para checagem informativa de status).
- `git` disponível no `PATH` — usado para clonar repositórios e detectar se você já está num.

## Instalação

Via Homebrew:

```sh
brew install gustavoleitao/tap/forge
```

Via script de instalação (baixa o binário da última release):

```sh
curl -fsSL https://raw.githubusercontent.com/gustavoleitao/forge/main/install.sh | sh
```

## Uso

```sh
forge init         # prepara o diretório atual para operar com o forge
forge spec create  # cria uma nova especificação, via entrevista de negócio com o Claude Code
forge version      # exibe a versão instalada
```

### `forge init`

1. Verifica as dependências (Claude Code obrigatório; GitLab CLI opcional).
2. Garante que você está num repositório git — se não estiver, pergunta o
   nome do diretório a criar e o endereço SSH de um repositório **já
   existente**, e clona (`git clone`). `forge` não cria repositórios remotos.
3. Se o `FORGE.md` ainda não existe (ou você confirmar que quer atualizá-lo),
   pergunta, um de cada vez, o nome e o endereço SSH de cada módulo do
   sistema. Para cada módulo:
   - Clona o repositório na **pasta irmã** do diretório atual (`../<nome>`) —
     pula se a pasta já existir.
   - Lê o `CLAUDE.md` do módulo (ou `AGENTS.md`, se não houver `CLAUDE.md`).
     **Se nenhum dos dois existir, o processo para com erro** — sem essa
     fonte não há como gerar o `FORGE.md`.
4. Usa o Claude Code para sintetizar, a partir do conteúdo de todos os
   `CLAUDE.md`/`AGENTS.md` lidos, o **`FORGE.md`**: uma seção por módulo com
   descrição, funcionamento e aspectos relevantes para quem for planejar
   mudanças no sistema. É a única fonte usada depois para planejar novas
   especificações.

`.forge/config.yaml` e `FORGE.md` são conteúdo real do projeto — devem ser
**commitados**, não ignorados, para que o time inteiro compartilhe o mesmo
contexto arquitetural.

`forge` nunca faz `git push` — os commits ficam a seu critério.

### `forge spec create`

Cria uma nova especificação de funcionalidade a partir de uma entrevista de
**negócio** conduzida pelo Claude Code (nunca perguntas técnicas):

1. Pergunta o tipo da especificação (Feature / Fix / Performance /
   Documentação), o nome, o **slug** (obrigatório, usado como nome do
   diretório) e uma descrição livre da funcionalidade.
2. Se houver um `FORGE.md` no repositório, seu conteúdo entra como contexto
   extra da entrevista (se não houver, a entrevista segue sem ele, só
   avisando).
3. O Claude conduz a entrevista uma pergunta de cada vez, mostrando a cada
   rodada quantas perguntas ainda faltam (estimativa, pode mudar). Ela
   continua automaticamente — para encerrar antes, pressione **ESC** a
   qualquer momento e a especificação é gerada com o que já foi conversado.
   Como garantia extra, há um teto de 8 perguntas: passado esse limite, a
   entrevista encerra sozinha.
4. Ao final, o Claude sintetiza a especificação de negócio em Markdown, e o
   `forge` grava em `specs/<slug>/spec.md`.

Comandos de refinamento de specs existentes e de manutenção contínua do
`FORGE.md` serão adicionados nas próximas iterações.

## Desenvolvimento

```sh
go build ./...
go run . version
go run . init

# build local multiplataforma sem publicar release
goreleaser build --snapshot --clean
```
