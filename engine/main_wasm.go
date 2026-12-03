//go:build js && wasm

package main

import (
	"encoding/json"
	"fmt"
	"syscall/js"
)

type call struct {
	GameReq
	Move  string   `json:"move"`
	SAN   []string `json:"san"`
	Level int      `json:"level"`
	Seed  int64    `json:"seed"`
	Nodes uint64   `json:"nodes"`
}

// Cada função recebe e devolve JSON: {"ok": ...} ou {"error": "..."}.
func export(fn func(c call) (any, error)) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) (out any) {
		defer func() {
			if r := recover(); r != nil {
				out = reply(nil, fmt.Errorf("erro interno: %v", r))
			}
		}()
		var c call
		if len(args) > 0 {
			if err := json.Unmarshal([]byte(args[0].String()), &c); err != nil {
				return reply(nil, err)
			}
		}
		return reply(fn(c))
	})
}

func reply(v any, err error) string {
	var b []byte
	if err != nil {
		b, _ = json.Marshal(map[string]string{"error": err.Error()})
	} else {
		b, _ = json.Marshal(map[string]any{"ok": v})
	}
	return string(b)
}

func main() {
	api := js.Global().Get("Object").New()
	api.Set("info", export(func(c call) (any, error) { return GetInfo(), nil }))
	api.Set("state", export(func(c call) (any, error) { return GetState(c.GameReq) }))
	api.Set("play", export(func(c call) (any, error) { return Play(c.GameReq, c.Move) }))
	api.Set("fromSan", export(func(c call) (any, error) { return FromSAN(c.FEN, c.SAN) }))
	api.Set("bestMove", export(func(c call) (any, error) { return BestMove(c.GameReq, c.Level, c.Seed) }))
	api.Set("evaluate", export(func(c call) (any, error) { return Evaluate(c.GameReq, c.Nodes) }))
	js.Global().Set("chessEngine", api)
	select {}
}
