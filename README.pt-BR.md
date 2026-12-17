<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1392" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1392" width="120"></p>

# ARA 1392 — Arquivo de Futuros Possíveis

**Uma cápsula do tempo digital para os metadados de registros de futuros possíveis — completude, risco de preservação e duplicados, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1392/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1392 preserva e audita os metadados de registros de futuros possíveis que você fornece (`id`, `title`, `year`, `type`, `tags`, `checksum`, `size_kb`, `retention_years`, `source`). Para cada registro, calcula a completude de metadados (campos presentes de 9), um risco de preservação (sem checksum +30, sem fonte +25 ou fonte única +15, tipo frágil como papel/fita/disquete/óptico/proprietário +20, sem tags +15, sem retenção +10; teto 100), a banda de risco (baixo/médio/alto/crítico), o ano de vencimento da retenção (`year + retention_years`) e códigos de problema. Detecta duplicados por `id` e por `checksum`, resume total / completos / em risco / duplicados / KB total e ordena por risco decrescente.

- Cápsula de integridade azul profundo (anel = 100 − risco médio) com prateleiras de registros, maior risco primeiro
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1392](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Go, só biblioteca padrão.

```bash
./bin/ara1392 demo            # --lang en|pt|es
./bin/ara1392 archive exemplo/registros.json
./bin/ara1392 grafico assets/grafico.svg
./bin/ara1392 serve           # http://127.0.0.1:13920
make check
```

## Demo determinística

```text
ARA 1392 — Arquivo de Futuros Possíveis (demo, 2026-12-17)
- FUT-2040-02  Orbital habitats workshop notes        risk 100 critical complete  44.4% expiry 0 issues missing_checksum,missing_source,fragile_type,missing_tags,missing_retention,incomplete_metadata
- FUT-2028-06  Neighborhood energy diaries            risk  65 high     complete  88.9% expiry 2025 issues missing_checksum,single_source,fragile_type,retention_expired,incomplete_metadata
- FUT-2030-03  River basin futures map                risk  15 low      complete 100.0% expiry 2034 issues single_source
6 registros · 4 completos · 2 em risco · 2 duplicados · 102408.0 KB no total · integridade 70.0%
```

## Exemplo de entrada

Veja [`exemplo/registros.json`](exemplo/registros.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline:

```json
{"records": [{"id": "FUT-2035-01", "title": "Coastal cities 2035 scenario", "year": 2026, "type": "pdf", "tags": ["climate", "cities"], "checksum": "sha256:aa01", "size_kb": 4820, "retention_years": 25, "source": "archive-a, archive-b"}]}
```

Fontes múltiplas são separadas por `,`, `;`, `+` ou `/`; fonte única aumenta o risco.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1392","porta":13920}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/archive` | analisa `{"records":[...]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1:13920`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Isto organiza metadados de registros de futuros possíveis que você fornece; cenários não são previsões; não é backup nem arquivo oficial — não substitui cópias de segurança reais nem arquivística profissional. Os riscos são heurísticas simples sobre os campos que você fornece; ele nunca lê nem verifica os arquivos de verdade.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
