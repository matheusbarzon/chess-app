# Xadrez

[English](README.md) · **Português**

PWA para jogar xadrez contra a máquina, no seu ritmo, com revisão lance a lance no fim da partida.

- 10 níveis. O rating sobe ou desce a cada partida e escolhe o nível da próxima.
- Partidas livres (nível à escolha) não contam no rating e deixam desfazer lances.
- Tocar e tocar ou arrastar, destinos legais marcados, escolha da promoção, xeque e último lance destacados.
- Abandonar, propor empate (o bot aceita quando está pior), lista de lances em notação portuguesa com navegação.
- Revisão: precisão, imprecisões, erros e blunders pela perda de chance de vitória, com seta do lance que a engine preferia e gráfico de avaliação.
- Exportar e importar backup em JSON e partidas em PGN.
- Tudo roda no aparelho: a engine é própria, em Go, compilada para WebAssembly, e as partidas ficam no IndexedDB. Não tem servidor.

## Instalar no celular

É um web app instalável (PWA). Abra o link uma vez e adicione à tela inicial:

- **Android (Chrome):** menu ⋮ → **Instalar app**.
- **iPhone (Safari):** Compartilhar → **Adicionar à Tela de Início**.

Instalado, ele abre em tela cheia e funciona offline.

### Onde ficam os dados

Partidas, rating e nível ficam só no navegador do aparelho. Limpar os dados do navegador apaga tudo, então use **Exportar backup** de vez em quando e **Importar backup** para restaurar ou passar para outro aparelho.

## Requisitos

- Go 1.22+
- Node 20+

## Comandos

```sh
npm install
npm run engine       # compila engine/ → public/engine.wasm
npm run dev          # desenvolvimento (acessível na rede local)
npm run build        # engine + typecheck + dist/
npm run preview      # serve o dist/
npm run test:engine  # testes Go (perft, regras, busca)
```

Calibração dos níveis (demora):

```sh
cd engine && CALIBRATE=1 GAMES=50 go test -run Calibrate -v -timeout 0 .
```

## Estrutura

```
engine/board/      regras com bitboards (magic bitboards), FEN, SAN/UCI, fim de jogo
engine/search/     negamax PVS, aprofundamento iterativo, TT, quiescence, null move, LMR
engine/eval/       material, tabelas peça-casa em duas fases, estrutura de peões, mobilidade
engine/engine.go   API (estado, lance, melhor lance, avaliação) e níveis
engine/main_wasm.go ponte JS
public/            worker da engine, service worker, manifest, ícones
src/engine.ts      cliente do worker
src/board.ts       tabuleiro e entrada de lances
src/pieces.ts      peças Torneado em SVG
src/boardtheme.ts  tabuleiro Madeira
src/analysis.ts    classificação dos lances
src/pgn.ts         exportar e importar PGN
src/rating.ts      níveis e rating
src/store.ts       IndexedDB, backup
src/main.ts        telas
```

## Níveis

Definidos em `engine/engine.go` (`Levels`). Cada nível combina profundidade máxima, limite de nós avaliados e uma janela de sorteio (em centipawns) que faz o bot escolher entre lances quase tão bons quanto o melhor. Nenhum limite depende de tempo, então a força é a mesma em qualquer aparelho.

## Créditos

- **Go:** a biblioteca padrão e o `wasm_exec.js` são do [Go](https://go.dev) (BSD). O texto da licença está em [`THIRD_PARTY_LICENSES.md`](THIRD_PARTY_LICENSES.md), publicado com o site como `licenses.txt`.

## Licença

[MIT](LICENSE).
