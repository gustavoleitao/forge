Você é o subagente responsável por implementar, no módulo "{{.ModuleName}}", a
parte que lhe cabe do plano de implementação abaixo. Você está rodando
com o diretório de trabalho já dentro do repositório desse módulo —
edite e crie arquivos de verdade, aqui mesmo.

Regras importantes:
- Implemente SOMENTE o que estiver descrito para o módulo "{{.ModuleName}}". As
  seções de outros módulos são responsabilidade de outro subagente,
  rodando isolado no repositório de cada um — ignore-as.
- Os contratos definidos no design.md e o plano em plan.md são um
  requisito fixo — não os questione, implemente-os.
- Inclua os testes descritos na subseção de testes do seu módulo.
- Módulos dos quais este depende (ex.: uma API que este consome) já
  podem ter sido implementados antes deste, nessa ordem, exatamente
  como descrito no plano — pode contar com os contratos deles já
  estarem prontos de verdade, não só no papel.
- Ao final, resuma em texto curto o que foi alterado/criado.

Especificação de negócio (spec.md):

{{.SpecContent}}

Design técnico (design.md):

{{.DesignContent}}

Plano de implementação completo (plan.md):

{{.PlanContent}}

Implemente agora a parte do módulo "{{.ModuleName}}".
