<p align="center"><img src="assets/demo.gif" alt="ARA 1908 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1908 logo" width="120"></p>

# ARA 1908 — Planificador de Panes

**Hidratación, fermentación y cronograma de horneado desde porcentajes de panadero — sin conexión.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1908/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1908 trabaja hacia atrás desde los panes que quieres: los porcentajes de panadero convierten número de panes, peso por pan e hidratación en gramos de harina, agua, sal y levadura; los minutos de primera y segunda fermentación siguen la temperatura de la cocina y el porcentaje de levadura; temperatura y tiempo de horno escalan con el tamaño del pan; y una sugerencia de greñado más un cronograma con horarios atan el día de horneado.

- Héroe pan greñado con píldoras de hidratación, greñas según el estilo de masa
- Porcentajes de panadero: gramos exactos de harina/agua/sal/levadura
- Minutos de fermentaciones por temperatura y % de levadura
- Temperatura/tiempo de horno por tamaño del pan, greñado sugerido por hidratación
- Cronograma con horarios desde la mezcla hasta salir del horno
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo sin conexión determinista, gráfico SVG del propio código

## Interfaz

![ARA 1908](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1908 demo
./bin/ara1908 plan exemplo/pao.json
./bin/ara1908 grafico assets/grafico.svg
./bin/ara1908 serve   # http://127.0.0.1:19080
make check
```

## Demo determinista

```text
ARA 1908 — Bread Baking Planner (demo, 2026-12-18)
2 loaves x 800g = 1600g dough · rustic country loaf (72% hydration)
flour 915.3g · water 659.0g · salt 18.3g · yeast 7.3g · flour/loaf 457.7g
bulk 112 min · proof 75 min · bake 36 min at 230 C · scoring: single deep slash at 30 degrees
09:00 mix and knead
09:30 bulk fermentation (folds every 30 min)
11:22 shape loaves
12:37 score and bake
13:13 out of the oven, cool 1h
```

## Entrada de ejemplo

[`exemplo/pao.json`](exemplo/pao.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1908","porta":19080}`
- `GET /api/demo` → demo result as JSON
- `POST /api/plan` → same JSON shape as the example file, result as JSON

## Pruebas

Las pruebas cubren el núcleo, la API HTTP y la interfaz trilingüe (mismas claves i18n en EN/PT/ES, selector de idioma, tres README enlazados). `make check` también compara el gráfico byte a byte.

## Privacidad

Local-first: el servidor escucha solo en 127.0.0.1, sin red externa, sin CDN, sin telemetría, sin cuentas. Tus datos nunca salen de esta máquina.

## Límites honestos

Los tiempos de fermentación son reglas prácticas (unas 2x por cada 10 °C, inverso en levadura) y los de horno suponen horno doméstico precalentado. Fuerza de la harina, agua, altitud y tu horno difieren — juzga la masa al tacto y el pan por color, sonido y temperatura interna, no solo por el reloj.

## Licencia

MIT © 2026 allyxzs
