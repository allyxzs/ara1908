<p align="center"><img src="assets/demo.gif" alt="ARA 1908 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1908 logo" width="120"></p>

# ARA 1908 — Planejador de Pães

**Hidratação, fermentação e cronograma de fornada a partir de porcentagens de padeiro — offline.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1908/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1908 trabalha de trás para frente a partir dos pães que você quer: porcentagens de padeiro transformam número de pães, peso por pão e hidratação em gramas de farinha, água, sal e fermento; minutos de primeira e segunda fermentação seguem temperatura da cozinha e porcentagem de fermento; temperatura e tempo de forno escalam com o tamanho do pão; e uma sugestão de corte mais um cronograma com horários amarram o dia de fornada.

- Herói pão cortado com pílulas de hidratação, cortes seguem o estilo da massa
- Porcentagens de padeiro: gramas exatas de farinha/água/sal/fermento
- Minutos de fermentações por temperatura e % de fermento
- Temperatura/tempo de forno por tamanho do pão, corte sugerido pela hidratação
- Cronograma com horários da mistura à saída do forno
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código

## Interface

![ARA 1908](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1908 demo
./bin/ara1908 plan exemplo/pao.json
./bin/ara1908 grafico assets/grafico.svg
./bin/ara1908 serve   # http://127.0.0.1:19080
make check
```

## Demo determinística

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

## Entrada de exemplo

[`exemplo/pao.json`](exemplo/pao.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1908","porta":19080}`
- `GET /api/demo` → demo result as JSON
- `POST /api/plan` → same JSON shape as the example file, result as JSON

## Testes

Os testes cobrem o núcleo, a API HTTP e a interface trilíngue (mesmas chaves i18n em EN/PT/ES, seletor de idioma, três READMEs linkados). O `make check` também confere o gráfico byte a byte.

## Privacidade

Local-first: o servidor escuta só em 127.0.0.1, sem rede externa, sem CDN, sem telemetria, sem contas. Seus dados nunca saem desta máquina.

## Limites honestos

Tempos de fermentação são regras práticas (cerca de 2x a cada 10 °C, inverso no fermento) e tempos de forno supõem forno doméstico preaquecido. Força da farinha, água, altitude e seu forno diferem — julgue a massa pelo toque e o pão pela cor, som e temperatura interna, não só pelo relógio.

## Licença

MIT © 2026 allyxzs
