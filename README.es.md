<p align="center"><img src="assets/demo.gif" alt="ARA 1268 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1268 logo" width="120"></p>

# ARA 1268 — Asistente de Equipos

**Tareas repetitivas de equipos sobre rieles — turnos, recordatorios y candidatas a automatización, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1268/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1268 organiza tareas repetitivas de equipos: desde la frecuencia, la última ejecución y los minutos por ejecución calcula qué está atrasado, vence hoy o viene pronto, la carga mensual de tiempo y qué tareas son candidatas a automatización (30+ minutos por ejecución).

- Línea de tiempo de recordatorios
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista offline, gráfico SVG del propio código

## Interfaz

![ARA 1268](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1268 demo
./bin/ara1268 planejar exemplo/tarefas.json
./bin/ara1268 grafico assets/grafico.svg
./bin/ara1268 serve   # http://127.0.0.1:12680
make check
```

## Demo determinista

```text
ARA 1268 — Team Assistant (demo, 2026-12-17)
- Weekly report          Ops      due  -2d  overdue    192.9 min/month
- Reminder digest        Support  due  +0d  due_today  450.0 min/month
- Shift schedule         People   due  +2d  upcoming   192.9 min/month
- Onboarding checklist   People   due  +4d  upcoming   171.4 min/month
- Invoice check          Finance  due +20d  upcoming    60.0 min/month
1 overdue · 2 due within 2 days · 17.8 h/month · 4 automation candidates
```

## Ejemplo de entrada

[`exemplo/tarefas.json`](exemplo/tarefas.json) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1268","porta":12680}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/planejar` | análisis principal (cuerpo JSON) |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1`, offline, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Un planificador local y organizador de recordatorios. No envía mensajes, no cambia calendarios ni automatiza nada por sí solo; los turnos y las decisiones sobre personas siguen siendo tuyos.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
