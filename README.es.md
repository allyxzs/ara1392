<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1392" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1392" width="120"></p>

# ARA 1392 — Archivo de Futuros Posibles

**Una cápsula del tiempo digital para los metadatos de registros de futuros posibles — completitud, riesgo de preservación y duplicados, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1392/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1392 preserva y audita los metadatos de registros de futuros posibles que aportas (`id`, `title`, `year`, `type`, `tags`, `checksum`, `size_kb`, `retention_years`, `source`). Para cada registro calcula la completitud de metadatos (campos presentes de 9), un riesgo de preservación (sin checksum +30, sin fuente +25 o fuente única +15, tipo frágil como papel/cinta/disquete/óptico/propietario +20, sin etiquetas +15, sin retención +10; tope 100), la banda de riesgo (bajo/medio/alto/crítico), el año de vencimiento de la retención (`year + retention_years`) y códigos de problema. Detecta duplicados por `id` y por `checksum`, resume total / completos / en riesgo / duplicados / KB total y ordena por riesgo descendente.

- Cápsula de integridad azul profundo (anillo = 100 − riesgo medio) con estantes de registros, mayor riesgo primero
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinística sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1392](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Go, solo biblioteca estándar.

```bash
./bin/ara1392 demo            # --lang en|pt|es
./bin/ara1392 archive exemplo/registros.json
./bin/ara1392 grafico assets/grafico.svg
./bin/ara1392 serve           # http://127.0.0.1:13920
make check
```

## Demo determinística

```text
ARA 1392 — Archivo de Futuros Posibles (demo, 2026-12-17)
- FUT-2040-02  Orbital habitats workshop notes        risk 100 critical complete  44.4% expiry 0 issues missing_checksum,missing_source,fragile_type,missing_tags,missing_retention,incomplete_metadata
- FUT-2028-06  Neighborhood energy diaries            risk  65 high     complete  88.9% expiry 2025 issues missing_checksum,single_source,fragile_type,retention_expired,incomplete_metadata
- FUT-2030-03  River basin futures map                risk  15 low      complete 100.0% expiry 2034 issues single_source
6 registros · 4 completos · 2 en riesgo · 2 duplicados · 102408.0 KB en total · integridad 70.0%
```

## Ejemplo de entrada

Mira [`exemplo/registros.json`](exemplo/registros.json) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión:

```json
{"records": [{"id": "FUT-2035-01", "title": "Coastal cities 2035 scenario", "year": 2026, "type": "pdf", "tags": ["climate", "cities"], "checksum": "sha256:aa01", "size_kb": 4820, "retention_years": 25, "source": "archive-a, archive-b"}]}
```

Las fuentes múltiples se separan con `,`, `;`, `+` o `/`; una fuente única aumenta el riesgo.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1392","porta":13920}` |
| GET | `/api/demo` | resumen de la demo determinística |
| POST | `/api/archive` | analiza `{"records":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Se ejecuta solo en `127.0.0.1:13920`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Esto organiza metadatos de registros de futuros posibles que aportas; los escenarios no son predicciones; no es una copia de seguridad ni un archivo oficial — no sustituye copias de seguridad reales ni la archivística profesional. Los riesgos son heurísticas simples sobre los campos que aportas; nunca lee ni verifica los archivos reales.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
