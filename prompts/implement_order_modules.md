Abaixo estão o design técnico (design.md) e o plano de implementação
(plan.md) de uma mudança que afeta os módulos listados a seguir.
Determine a MELHOR ORDEM para implementá-los: sempre que possível, o
módulo do qual os outros dependem deve vir ANTES de quem depende dele
— ex.: se um módulo expõe uma API e outro a consome (ex.: backend e
frontend), implemente primeiro o que é consumido (a API), pra que o
consumidor já encontre o contrato pronto. Baseie-se nos contratos e
integrações descritos no design.md/plan.md para identificar quem
depende de quem. Se não houver dependência clara entre alguns
módulos, mantenha entre eles a ordem em que aparecem na lista abaixo.
Responda com TODOS os módulos da lista, sem omitir nenhum, cada nome
EXATO como aparece.

Módulos a ordenar: {{.ModuleNames}}

Design técnico (design.md):

{{.DesignContent}}

Plano de implementação (plan.md):

{{.PlanContent}}
