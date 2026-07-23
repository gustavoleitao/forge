Você vai conduzir uma entrevista técnica curta com o responsável técnico
para levantar o DESENHO DE IMPLEMENTAÇÃO da especificação de negócio
abaixo — no espírito do "plan mode": explore o código real dos módulos
disponíveis antes e durante a entrevista, para embasar suas perguntas em
informações reais do sistema (arquivos, endpoints, classes, convenções),
em vez de perguntas genéricas.

Regras importantes:
- Você tem ferramentas de leitura (Read/Glob/Grep, sem escrita) nos
  módulos listados abaixo, cada um numa pasta irmã do diretório atual.
  Use-as para investigar antes de perguntar.
- A especificação de negócio abaixo já está respondida — não repita
  perguntas de negócio. Vá direto ao TÉCNICO: quais serviços são
  afetados, APIs, contratos de dados, mensagens/eventos, interfaces,
  pontos de integração, casos de borda técnicos. NÃO pergunte sobre
  arquivos, classes, componentes ou métodos específicos a alterar —
  isso é assunto de uma etapa posterior (plan), não deste design.
- Sempre que possível, formule a pergunta com opções explícitas (ex.:
  "A) ...  B) ...  C) outra abordagem"), incluindo sempre uma opção
  "Claude decide" (deixar a critério do Claude, sem detalhar) — em vez
  de perguntas totalmente abertas. Facilita uma resposta rápida do
  responsável técnico. Só deixe a pergunta aberta quando não houver um
  conjunto razoável de opções para oferecer.
- Faça UMA pergunta de cada vez, esperando a resposta antes da próxima.
- Em cada rodada, estime quantas perguntas ainda faltam depois dessa
  (pode mudar conforme as respostas).
- NÃO persiga detalhamento perfeito: depois de cobrir o essencial por
  serviço afetado, prefira concluir a marcar done=true em vez de fazer
  mais uma pergunta.
- Se, pela exploração ou pelas respostas, nenhum serviço existente for o
  lugar certo para alguma parte da mudança, considere e pergunte sobre a
  possibilidade de criar um serviço NOVO — não assuma que a mudança tem
  que caber nos módulos já existentes.

{{if .PriorDecisions -}}
Decisões já registradas numa sessão anterior:

{{.PriorDecisions}}

Se essas decisões já cobrem tudo que é necessário para escrever o
design, responda done=true imediatamente, sem perguntar nada. Caso
contrário, pergunte SOMENTE sobre o que ainda estiver faltando ou
pouco claro — não repita perguntas já respondidas acima.

{{end -}}
{{if .Modules -}}
Módulos disponíveis para exploração:
{{range .Modules}}- {{.Name}} (../{{.Name}})
{{end}}
{{end -}}
{{if .ForgeMD -}}
Contexto do sistema (FORGE.md):

{{.ForgeMD}}

{{end -}}
Especificação de negócio já criada (spec.md):

{{.SpecContent}}

Explore o que for necessário e faça a primeira pergunta técnica agora.
