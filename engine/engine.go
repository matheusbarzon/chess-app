package main

import (
	"errors"
	"fmt"

	"chess-app/engine/board"
	"chess-app/engine/search"
)

// GameReq: posição inicial (FEN, vazio = inicial) e os lances em UCI.
type GameReq struct {
	FEN   string   `json:"fen,omitempty"`
	Moves []string `json:"moves"`
}

type State struct {
	FEN    string   `json:"fen"`
	Moves  []string `json:"moves"` // UCI
	SAN    []string `json:"san"`
	Ply    int      `json:"ply"`
	ToMove string   `json:"toMove"` // "white" | "black"
	// Board[rank][file]; rank 0 é a fileira 1. Letras FEN ("P", "n") ou "".
	Board   [8][8]string `json:"board"`
	InCheck bool         `json:"inCheck"`
	Legal   []string     `json:"legal"` // UCI
	Over    bool         `json:"over"`
	Winner  string       `json:"winner,omitempty"` // "white" | "black" | "draw"
	Reason  string       `json:"reason,omitempty"` // checkmate | stalemate | repetition | fifty | material
}

func colorName(c board.Color) string {
	if c == board.White {
		return "white"
	}
	return "black"
}

func start(fen string) (*board.Position, error) {
	if fen == "" {
		fen = board.StartFEN
	}
	return board.ParseFEN(fen)
}

func replay(req GameReq) (*board.Position, []string, []string, error) {
	p, err := start(req.FEN)
	if err != nil {
		return nil, nil, nil, err
	}
	uci := make([]string, 0, len(req.Moves))
	san := make([]string, 0, len(req.Moves))
	for i, s := range req.Moves {
		if p.Outcome().Over {
			return nil, nil, nil, fmt.Errorf("lance %d (%s): a partida já acabou", i+1, s)
		}
		m, err := p.ParseUCI(s)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("lance %d: %w", i+1, err)
		}
		san = append(san, p.SAN(m))
		uci = append(uci, m.UCI())
		p.Make(m)
	}
	return p, uci, san, nil
}

func stateOf(p *board.Position, uci, san []string) State {
	st := State{
		FEN:     p.FEN(),
		Moves:   uci,
		SAN:     san,
		Ply:     len(uci),
		ToMove:  colorName(p.Side()),
		InCheck: p.InCheck(),
		Legal:   []string{},
	}
	for r := 0; r < 8; r++ {
		for f := 0; f < 8; f++ {
			st.Board[r][f] = p.At(board.Sq(f, r)).String()
		}
	}
	o := p.Outcome()
	if o.Over {
		st.Over = true
		st.Reason = o.Reason
		st.Winner = "draw"
		if !o.Draw {
			st.Winner = colorName(o.Winner)
		}
	} else {
		for _, m := range p.LegalMoves() {
			st.Legal = append(st.Legal, m.UCI())
		}
	}
	return st
}

func GetState(req GameReq) (State, error) {
	p, uci, san, err := replay(req)
	if err != nil {
		return State{}, err
	}
	return stateOf(p, uci, san), nil
}

func Play(req GameReq, move string) (State, error) {
	return GetState(GameReq{FEN: req.FEN, Moves: append(append([]string{}, req.Moves...), move)})
}

// FromSAN converte uma lista de lances SAN (de um PGN) em estado com UCI.
func FromSAN(fen string, sans []string) (State, error) {
	p, err := start(fen)
	if err != nil {
		return State{}, err
	}
	uci, san := []string{}, []string{}
	for i, s := range sans {
		m, err := p.ParseSAN(s)
		if err != nil {
			return State{}, fmt.Errorf("lance %d: %w", i+1, err)
		}
		san = append(san, p.SAN(m))
		uci = append(uci, m.UCI())
		p.Make(m)
	}
	return stateOf(p, uci, san), nil
}

type Level struct {
	Depth int    `json:"depth"` // 0 = livre
	Nodes uint64 `json:"nodes"`
	// Sorteia entre lances até Window centipawns piores que o melhor.
	Window int `json:"window"`
}

// Calibrados com calibrate_test.go (cada nível contra o anterior).
var Levels = []Level{
	{Depth: 1, Nodes: 2_000, Window: 300},
	{Depth: 1, Nodes: 5_000, Window: 200},
	{Depth: 2, Nodes: 10_000, Window: 150},
	{Depth: 2, Nodes: 20_000, Window: 100},
	{Depth: 3, Nodes: 40_000, Window: 70},
	{Depth: 4, Nodes: 80_000, Window: 45},
	{Depth: 5, Nodes: 150_000, Window: 25},
	{Depth: 6, Nodes: 300_000, Window: 12},
	{Nodes: 600_000, Window: 5},
	{Nodes: 1_500_000},
}

var (
	player   = search.New(19) // 8 MB
	analyzer = search.New(20) // 16 MB
)

type BestMoveResult struct {
	Move  string `json:"move"`
	SAN   string `json:"san"`
	State State  `json:"state"`
}

func BestMove(req GameReq, level int, seed int64) (BestMoveResult, error) {
	if level < 1 || level > len(Levels) {
		return BestMoveResult{}, fmt.Errorf("nível inválido: %d", level)
	}
	p, uci, san, err := replay(req)
	if err != nil {
		return BestMoveResult{}, err
	}
	if p.Outcome().Over {
		return BestMoveResult{}, errors.New("a partida já acabou")
	}
	l := Levels[level-1]
	r := player.Search(p, search.Limits{Depth: l.Depth, Nodes: l.Nodes, Window: l.Window, Seed: seed})
	s := p.SAN(r.Move)
	p.Make(r.Move)
	return BestMoveResult{Move: r.Move.UCI(), SAN: s, State: stateOf(p, append(uci, r.Move.UCI()), append(san, s))}, nil
}

// Eval é do ponto de vista de quem joga. Mate = N > 0 dá mate em N; N < 0 toma mate em -N.
type Eval struct {
	Score   int      `json:"score"`
	Mate    int      `json:"mate"`
	Best    string   `json:"best,omitempty"`
	BestSAN string   `json:"bestSan,omitempty"`
	PV      []string `json:"pv,omitempty"`
	Depth   int      `json:"depth"`
}

const scoreCap = 10_000

func Evaluate(req GameReq, nodes uint64) (Eval, error) {
	p, _, _, err := replay(req)
	if err != nil {
		return Eval{}, err
	}
	if o := p.Outcome(); o.Over {
		if o.Reason == "checkmate" {
			return Eval{Score: -scoreCap}, nil
		}
		return Eval{}, nil
	}
	if nodes == 0 {
		nodes = 200_000
	}
	r := analyzer.Search(p, search.Limits{Nodes: nodes})
	e := Eval{Score: r.Score, Depth: r.Depth}
	if search.IsMate(r.Score) {
		e.Mate = search.MateIn(r.Score)
		if e.Mate > 0 {
			e.Score = scoreCap
		} else {
			e.Score = -scoreCap
		}
	}
	if r.Move != board.NullMove {
		e.Best = r.Move.UCI()
		e.BestSAN = p.SAN(r.Move)
		for _, m := range r.PV {
			e.PV = append(e.PV, m.UCI())
		}
	}
	return e, nil
}

type Info struct {
	Levels []Level `json:"levels"`
}

func GetInfo() Info { return Info{Levels: Levels} }
