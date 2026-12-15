# ARA 513 — Contratos Comerciais

![Demo do ARA 513: mesa de assinatura com a carteira de contratos e o lacre carimbando](assets/demo.gif)

<img src="assets/logo.svg" alt="Logo do ARA 513: lacre de cera e caneta-tinteiro" width="120">

**Nenhum contrato vence no susto: prazos, cláusulas e avisos sobre a mesa, antes da assinatura.**

Agente local e privado da família ARA 5xx (Agentes de Domínio) para
organizar os contratos de negócio da empresa: partes, prazos, valor
mensal, cláusulas-chave registradas, vencimentos próximos e a
data-limite para avisar que não quer renovar. Roda só na sua máquina,
em `127.0.0.1:5130`, sem rede externa, sem CDN e sem telemetria —
Go com biblioteca padrão apenas, zero dependências.

> **Ressalva importante:** o ARA 513 **não é assessoria jurídica nem
> gera minuta válida**; apenas organiza prazos e registros dos
> contratos que você cadastra. Para redigir, revisar ou rescindir um
> contrato, procure um advogado.

## O que ele faz

- **Carteira de contratos** em JSON: título, contraparte, tipo, início,
  vencimento, valor mensal, renovação automática, dias de aviso prévio
  e as cláusulas-chave que você registrou (título + resumo seu).
- **Situação de cada contrato** na data de referência: `vigente`,
  `vence em breve` (até 30 dias), `vencido` ou `encerrado`
  (status `encerrado`/`rescindido` sai do radar).
- **Data-limite do aviso de não renovação** = vencimento menos os dias
  de aviso prévio registrados, com alerta quando esse prazo já passou
  — o clássico contrato que renova sozinho porque ninguém avisou.
- **Valor mensal ativo** (vigentes + os que vencem em breve) e o
  equivalente anual; vencidos e encerrados ficam fora da soma, mas
  continuam listados.
- **Alertas** de vencido, de vencimento próximo, de aviso perdido e de
  contrato ativo sem nenhuma cláusula-chave registrada.
- **Mesa de assinatura** na web: papel de contrato sobre mesa de
  madeira, caneta-tinteiro, tinteiro, lacre de cera e linhas de
  assinatura — com a carteira da demo e reexame em outra data.

## Exemplo conferido (demo)

`./bin/ara513 demo` — dados fictícios fixos, referência 2026-12-15,
saída real:

```text
ARA 513 — Contratos Comerciais (demo local, dados fictícios)
Carteira: Oficina Aurora (empresa fictícia) · referência 2026-12-15
Contratos: 5 · vigentes 2 · vencem em breve 2 · vencidos 1 · encerrados 0
Valor mensal ativo: R$ 21.040,00 (R$ 252.480,00 por ano)
Cláusulas-chave registradas: 10
Por vencimento:
  CT-2025-040 · Distribuição regional      Vetor Logística              vence 2026-11-30 (-15 dias) · vencido · R$ 7.300,00/mês
      aviso: sem renovação automática registrada · cláusulas: [Exclusividade regional]
  CT-2026-021 · Suporte de TI              Nuvem Clara Tecnologia       vence 2026-12-20 (+5 dias) · vence em breve · R$ 2.390,00/mês
      aviso: prazo de aviso de não renovação já passou (era 2026-12-05) · cláusulas: [SLA de atendimento Confidencialidade]
  CT-2026-014 · Fornecimento de embalagens Papelaria Horizonte Ltda     vence 2027-01-09 (+25 dias) · vence em breve · R$ 4.850,00/mês
      aviso: prazo de aviso de não renovação já passou (era 2026-12-10) · cláusulas: [Reajuste anual Multa por atraso de entrega Pedido mínimo]
  CT-2026-008 · Consultoria contábil       Prisma Contábil              vence 2027-03-31 (+106 dias) · vigente · R$ 1.800,00/mês
      aviso: aviso de não renovação até 2027-01-30 · cláusulas: [Entrega mensal Reajuste anual]
  CT-2025-003 · Locação do galpão          Imobiliária Serra Azul       vence 2027-06-30 (+197 dias) · vigente · R$ 12.000,00/mês
      aviso: sem renovação automática registrada · cláusulas: [Reajuste anual Multa rescisória]
Próximo vencimento: Suporte de TI em 2026-12-20 (daqui a 5 dias)
Alertas:
  - Distribuição regional (Vetor Logística) venceu há 15 dias, em 2026-11-30
  - Suporte de TI (Nuvem Clara Tecnologia) vence em 5 dias, em 2026-12-20
  - Suporte de TI: prazo de aviso de não renovação já passou (era 2026-12-05)
  - Fornecimento de embalagens (Papelaria Horizonte Ltda) vence em 25 dias, em 2027-01-09
  - Fornecimento de embalagens: prazo de aviso de não renovação já passou (era 2026-12-10)
Ressalva: não é assessoria jurídica nem gera minuta válida; apenas organiza prazos e registros dos contratos que você cadastra. Para redigir, revisar ou rescindir um contrato, procure um advogado.
```

## A mesa de assinatura

![Print da mesa de assinatura do ARA 513](assets/print.png)

## Gráfico

Gerado pelo próprio código (`./bin/ara513 grafico assets/grafico.svg`),
determinístico byte a byte:

![Gráfico de valor mensal por contrato](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. O lançador compila o binário na primeira chamada:

```sh
./bin/ara513 demo                                   # demonstração offline
./bin/ara513 analisar exemplo/contratos.json        # resume sua carteira (JSON)
./bin/ara513 analisar exemplo/contratos.json 2027-01-01
./bin/ara513 grafico assets/grafico.svg             # gráfico SVG
./bin/ara513 serve                                  # http://127.0.0.1:5130
./bin/ara513 --version
```

O formato da carteira está em [`exemplo/contratos.json`](exemplo/contratos.json):
copie, troque pelos seus contratos (partes, prazos, valores e o resumo
das cláusulas que importam) e rode `analisar` com a data de referência
que quiser — sem data, usa a referência fixa da demo (2026-12-15).

## API (só localhost)

| Rota | Método | O que devolve |
| --- | --- | --- |
| `/api/health` | GET | `{"ok":true,"agente":"ara513","porta":5130}` |
| `/api/demo` | GET | resumo da carteira fictícia da demo |
| `/api/carteira-demo` | GET | a carteira fictícia da demo (para reexaminar em outra data) |
| `/api/analisar` | POST | `{"carteira": {...}, "referencia": "AAAA-MM-DD"}` → resumo com situações, avisos e alertas |

## Testes

```sh
make test    # go vet + go test
make check   # testes + grafico com diff + demo + analisar no exemplo
```

Os testes cobrem os limites da situação (30/31 dias, vencido,
encerrado), a data-limite do aviso, os totais e alertas da demo,
validações (título/contraparte obrigatórios, datas, valor e aviso
negativos, id duplicado, cláusula sem título), formatação em reais,
demo e gráfico determinísticos e o servidor (health, demo, POST,
erros e a página da mesa de assinatura).

## Privacidade

Tudo local: o servidor escuta só em `127.0.0.1:5130`, nada sai da sua
máquina, não há conta, nuvem, CDN nem telemetria. Seus contratos são
arquivos JSON seus, lidos na hora do comando.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [`LICENSE`](LICENSE).
