# Chess

**English** · [Português](README.pt-BR.md)

A PWA for playing chess against the computer at your own pace, with a move-by-move review at the end of each game. The interface is in Portuguese.

- 10 levels. Your rating goes up or down after each game and picks the next level.
- Casual games (any level) don't count for rating and allow takebacks.
- Tap-tap or drag, legal destinations, promotion picker, check and last-move highlights.
- Resign, offer a draw (the bot accepts when it's worse), move list with navigation.
- Review: accuracy, inaccuracies, mistakes and blunders based on lost winning chances, with an arrow for the engine's preferred move and an evaluation chart.
- JSON backup export/import and PGN export/import.
- Everything runs on the device: the engine is written from scratch in Go and compiled to WebAssembly, and games live in IndexedDB. No server.

## Requirements

- Go 1.22+
- Node 20+

## Commands

```sh
npm install
npm run engine       # builds engine/ → public/engine.wasm
npm run dev          # dev server (reachable on the LAN)
npm run build        # engine + typecheck + dist/
npm run preview      # serves dist/
npm run test:engine  # Go tests (perft, rules, search)
```

Level calibration (slow):

```sh
cd engine && CALIBRATE=1 GAMES=50 go test -run Calibrate -v -timeout 0 .
```

## Levels

Defined in `engine/engine.go` (`Levels`): max depth, a node limit and a randomization window in centipawns. No limit depends on time, so strength is the same on any device.

## Credits

- **Go:** the standard library and `wasm_exec.js` come from [Go](https://go.dev) (BSD). See [`THIRD_PARTY_LICENSES.md`](THIRD_PARTY_LICENSES.md), published with the site as `licenses.txt`.

## License

[MIT](LICENSE).
