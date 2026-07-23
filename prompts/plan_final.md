Com base em toda a conversa e na exploração do código acima, escreva o
corpo de um plan.md: o plano de implementação técnico, organizado em
uma seção por serviço/módulo AFETADO (só os que realmente precisam
mudar — não liste módulos irrelevantes). Para cada serviço, seja
específico e concreto (cite nomes reais de arquivos, endpoints, classes
etc. quando encontrados na exploração, em vez de descrições genéricas):

- Arquivos e/ou classes/módulos a serem criados ou alterados
- Métodos/funções a serem criados ou alterados, com uma descrição breve
  do que cada um faz
- Como os contratos definidos no design.md (APIs, mensagens/eventos) se
  encaixam na estrutura de código existente
- Outros pontos de implementação relevantes (migrações, configuração, etc.)
- Testes unitários a serem escritos (ou atualizados): SEMPRE inclua esta
  subseção para todo serviço/módulo afetado, mesmo que as demais sejam
  curtas — nunca a omita. O objetivo é cobrir o maior número de linhas
  possível do código criado/alterado, e cobrir explicitamente cada regra
  de negócio citada na especificação/design (casos de sucesso, de borda
  e de erro). Descreva os cenários em termos de comportamento esperado
  (entrada/situação → resultado esperado), não apenas nomes de função de
  teste.

Os contratos definidos no design.md são um requisito fixo — não os
questione nem proponha alterá-los, só detalhe como implementá-los. Não
repita um título de nível 1 nem o design técnico — isso já está em outro
arquivo. Responda APENAS com o conteúdo Markdown do corpo — sem nenhum
texto antes ou depois.
