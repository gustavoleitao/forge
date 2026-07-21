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
forge init                 # prepara o diretório atual para operar com o forge
forge spec create <slug>   # cria uma nova especificação, via entrevista de negócio com o Claude Code
forge spec design <slug>   # produz o design técnico (design.md: contratos, APIs, mensagens), via entrevista com o responsável técnico
forge spec plan <slug>     # produz o plano de implementação (plan.md: arquivos, classes, métodos), via entrevista com o responsável técnico
forge version              # exibe a versão instalada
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

1. O **slug** é passado como argumento (`forge spec create <slug>`) — não é
   perguntado. Em seguida, pergunta o tipo da especificação (Feature / Fix /
   Performance / Documentação), o nome e uma descrição livre da
   funcionalidade.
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
5. Cada pergunta e resposta da entrevista é gravada, na hora, em
   `specs/<slug>/spec-decisions.md`.

**Rodar de novo no mesmo slug** é suportado: se `spec-decisions.md` já
existir, essas decisões entram como contexto, e é o próprio Claude quem
avalia se já bastam (regenera `spec.md` sem perguntar nada) ou se ainda
falta algo (pergunta só o que faltar, sem repetir o que já foi respondido).
Se `spec.md` já existir, o `forge` avisa e pede confirmação antes de
atualizá-lo.

### `forge spec design`

Produz o **design técnico** de uma especificação já criada — contratos,
APIs e mensagens, por serviço afetado, sem entrar em arquivos, classes ou
métodos — a partir de uma entrevista **técnica** com o responsável técnico:

1. Exige que `specs/<slug>/spec.md` já exista (senão, erro pedindo para
   rodar `forge spec create <slug>` primeiro).
2. Clona (se necessário) todos os módulos listados no `.forge/config.yaml`
   na pasta irmã do diretório atual, e concede ao Claude acesso de
   **leitura** a eles (`--add-dir` + `--permission-mode plan` — o mesmo
   "plan mode" do Claude Code, só exploração, nunca escrita).
3. O Claude explora o código real dos módulos (`Read`/`Glob`/`Grep`) e
   conduz a entrevista técnica uma pergunta de cada vez (APIs afetadas,
   contratos de dados, mensagens/eventos, interfaces, integrações) — mesma
   UX do `spec create` (progresso estimado, ESC encerra cedo, teto de 8
   perguntas).
4. Ao final, escreve `specs/<slug>/design.md`: uma seção por serviço
   **afetado** (incluindo, se for o caso, a sugestão de um serviço novo),
   com a interface **externa** de cada contrato de forma concreta — API
   REST (rota + método + corpo), mensageria (fila/tópico + formato) ou
   gRPC (serviço + schema). Não menciona arquivos, classes ou métodos —
   isso fica para o `forge spec plan`.
5. Cada pergunta e resposta da entrevista técnica é gravada, na hora, em
   `specs/<slug>/design-decisions.md`.

**Rodar de novo no mesmo slug** funciona igual ao `spec create`: decisões
anteriores em `design-decisions.md` entram como contexto, o Claude avalia
se já bastam ou se falta algo, e `design.md` é regenerado a partir de
decisões antigas + novas. Se já existir, o `forge` avisa e pede confirmação
antes de atualizá-lo.

### `forge spec plan`

Produz o **plano de implementação** de um design técnico já criado — os
arquivos, classes e métodos envolvidos, por serviço afetado — a partir de
uma entrevista **técnica** com o responsável técnico:

1. Exige que `specs/<slug>/design.md` já exista (senão, erro pedindo para
   rodar `forge spec design <slug>` primeiro).
2. Mesmo acesso de **leitura** aos módulos que o `spec design` (clona os
   módulos do `.forge/config.yaml` na pasta irmã, `--add-dir` +
   `--permission-mode plan`).
3. O Claude explora o código real dos módulos e conduz sua própria
   entrevista técnica uma pergunta de cada vez — agora no nível de
   implementação (arquivos/classes/módulos a mexer, métodos/funções a
   criar ou alterar, migrações, configuração), tomando os contratos do
   `design.md` como fixos, não sujeitos a renegociação. Mesma UX dos
   demais comandos (progresso estimado, ESC encerra cedo, teto de 8
   perguntas).
4. Ao final, escreve `specs/<slug>/plan.md`: uma seção por serviço
   **afetado**, concreto, citando nomes reais de arquivos, classes e
   métodos encontrados na exploração.
5. Cada pergunta e resposta da entrevista é gravada, na hora, em
   `specs/<slug>/plan-decisions.md`.

**Rodar de novo no mesmo slug** funciona igual aos demais comandos:
decisões anteriores em `plan-decisions.md` entram como contexto, o Claude
avalia se já bastam ou se falta algo, e `plan.md` é regenerado a partir de
decisões antigas + novas. Se já existir, o `forge` avisa e pede
confirmação antes de atualizá-lo.

Um futuro `forge spec refine <slug>` vai cuidar de refinar o `spec.md`
(negócio) em si — um comando distinto deste.

## Desenvolvimento

```sh
go build ./...
go run . version
go run . init

# build local multiplataforma sem publicar release
goreleaser build --snapshot --clean
```
