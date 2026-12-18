<p align="center"><img src="assets/demo.gif" alt="ARA 1572 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1572 logo" width="120"></p>

# ARA 1572 — Guía de Derechos Indígenas

**Guía con mapa del territorio para organizar lo conocido, parcial o desconocido sobre derechos indígenas — con respeto y localmente.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1572/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1572 organiza temas de estudio sobre derechos de los pueblos indígenas (tierra, consulta libre previa e informada, salud, educación, lengua), sigue lo conocido/parcial/desconocido y arma próximos pasos respetuosos hacia fuentes oficiales e indígenas.

- Panel oscuro premium con panel héroe propio (Panel mapa del territorio), registros clicables y barras de prioridad
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico generado por el propio código

## Interfaz

![ARA 1572](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1572 demo
./bin/ara1572 guide exemplo/topics.json
./bin/ara1572 grafico assets/grafico.svg
./bin/ara1572 serve   # http://127.0.0.1:15720
make check
```

## Demo determinista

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

## Ejemplo de entrada

Ver [`exemplo/`](exemplo/) — datos ficticios fijos (fecha de referencia 2026-12-18), totalmente sin conexión. Cada ítem: `name`, `kind`, `level` (1–5), `status`, `evidence` (nº de evidencias/documentos archivados).

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1572","porta":15720}` |
| GET | `/api/demo` | deterministic demo |
| POST | `/api/guide` | analyze `{"items":[...]}` |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Límites jurídicos honestos: este es un organizador local y guía en lenguaje sencillo, basado solo en los datos que aportas. NO es asesoramiento jurídico y no sustituye a un abogado, la defensoría pública ni organismos oficiales. Las leyes, plazos y procedimientos varían según el lugar y cambian con el tiempo: confirma siempre en fuentes oficiales y con profesionales cualificados antes de actuar.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
