Com base em toda a conversa e na exploração do código acima, escreva o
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
  assunto do plan.md (gerado depois, por `forge spec plan`). O
  design.md é só a interface externa e as decisões de contrato que um
  desenvolvedor precisa saber antes de abrir o código.

Não repita um título de nível 1 nem a especificação de negócio — isso já
está em outro arquivo. Responda APENAS com o conteúdo Markdown do corpo
— sem nenhum texto antes ou depois.
