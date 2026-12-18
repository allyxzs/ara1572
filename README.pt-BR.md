<p align="center"><img src="assets/demo.gif" alt="ARA 1572 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1572 logo" width="120"></p>

# ARA 1572 — Guia de Direitos Indígenas

**Guia com mapa do território para organizar o que se sabe, o que é parcial ou desconhecido sobre direitos indígenas — com respeito e localmente.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1572/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1572 organiza temas de estudo sobre direitos dos povos indígenas (terra, consulta livre prévia e informada, saúde, educação, língua), acompanha o que é conhecido/parcial/desconhecido e monta próximos passos respeitosos apontando para fontes oficiais e indígenas.

- Dashboard escuro premium com painel-herói próprio (Painel mapa do território), registros clicáveis e barras de prioridade
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico gerado pelo próprio código

## Interface

![ARA 1572](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1572 demo
./bin/ara1572 guide exemplo/topics.json
./bin/ara1572 grafico assets/grafico.svg
./bin/ara1572 serve   # http://127.0.0.1:15720
make check
```

## Demo determinística

```text
ARA 1572 — Indigenous Rights Guide (demo, 2026-12-18)
- Consultation protocol basics · consultation · level 5/5 · unknown · evidence 0
- Demarcation stages overview · land · level 5/5 · partial · evidence 3
- Territory protection against invasion · land · level 5/5 · unknown · evidence 1
- Differentiated health care · health · level 4/5 · partial · evidence 2
- Intercultural education rights · education · level 3/5 · known · evidence 4
- Language revitalization support · language · level 3/5 · partial · evidence 1
6 records · readiness 42% · urgent open 4 · avg level 4.17
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios fixos (data de referência 2026-12-18), totalmente offline. Cada item: `name`, `kind`, `level` (1–5), `status`, `evidence` (nº de evidências/documentos arquivados).

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1572","porta":15720}` |
| GET | `/api/demo` | deterministic demo |
| POST | `/api/guide` | analyze `{"items":[...]}` |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com preferência salva em `localStorage`.

## Limites honestos

Limites jurídicos honestos: este é um organizador local e guia em linguagem simples, baseado apenas nos dados que você fornece. NÃO é aconselhamento jurídico e não substitui advogado, Defensoria Pública nem órgãos oficiais. Leis, prazos e procedimentos variam por lugar e mudam com o tempo — confirme sempre em fontes oficiais e com profissionais qualificados antes de agir.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
