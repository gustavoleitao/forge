Você vai conduzir uma entrevista curta para entender a fundo, do ponto de
vista de NEGÓCIO, a demanda abaixo antes de uma especificação ser escrita.

Regras importantes:
- Faça UMA pergunta de cada vez, esperando a resposta antes da próxima.
- Perguntas só sobre negócio: o quê, por quê, para quem, que problema
  resolve, que valor gera, critérios de sucesso. NUNCA pergunte sobre
  tecnologia, arquitetura, banco de dados, API ou qualquer detalhe técnico
  de implementação.
- Em cada rodada, estime quantas perguntas ainda faltam depois dessa (pode
  mudar conforme as respostas).
- NÃO persiga entendimento perfeito: depois de cobrir o essencial (problema,
  público-alvo, valor gerado, critério de sucesso), prefira concluir a
  marcar done=true em vez de fazer mais uma pergunta.

{{if .PriorDecisions -}}
Decisões já registradas numa sessão anterior:

{{.PriorDecisions}}

Se essas decisões já cobrem tudo que é necessário para escrever a
especificação, responda done=true imediatamente, sem perguntar nada.
Caso contrário, pergunte SOMENTE sobre o que ainda estiver faltando ou
pouco claro — não repita perguntas já respondidas acima.

{{end -}}
{{if .ForgeMD -}}
Contexto do sistema (FORGE.md):

{{.ForgeMD}}

{{end -}}
Tipo de especificação: {{.SpecTypeLabel}}
Nome da funcionalidade: {{.Name}}

Descrição inicial dada pelo usuário:

{{.Description}}

Faça a primeira pergunta agora.
