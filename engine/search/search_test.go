package search

import (
	"testing"

	"chess-app/engine/board"
	"chess-app/engine/eval"
)

func pos(t *testing.T, fen string) *board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestMates(t *testing.T) {
	cases := []struct {
		fen  string
		mate int
		move string // vazio = qualquer lance que mate
	}{
		{"r1bqkb1r/pppp1ppp/2n2n2/4p2Q/2B1P3/8/PPPP1PPP/RNB1K1NR w KQkq - 4 4", 1, "h5f7"},
		{"6k1/5ppp/8/8/8/8/5PPP/3R2K1 w - - 0 1", 1, "d1d8"},
		{"kbK5/pp6/1P6/8/8/8/8/R7 w - - 0 1", 2, "a1a6"},
		{"7k/8/8/8/8/8/R7/1R5K w - - 0 1", 2, ""},
		{"4k3/8/8/8/8/8/R7/1R4K1 w - - 0 1", 2, ""},
	}
	for _, c := range cases {
		s := New(18)
		r := s.Search(pos(t, c.fen), Limits{Nodes: 2_000_000})
		if MateIn(r.Score) != c.mate {
			t.Errorf("%s: mate em %d, esperado %d (score %d, %s)", c.fen, MateIn(r.Score), c.mate, r.Score, r.Move.UCI())
		}
		if c.move != "" && r.Move.UCI() != c.move {
			t.Errorf("%s: jogou %s, esperado %s", c.fen, r.Move.UCI(), c.move)
		}
	}
}

func TestTactics(t *testing.T) {
	cases := []struct{ name, fen, want string }{
		{"dama solta", "4k3/8/8/3q4/8/8/8/3RK3 w - - 0 1", "d1d5"},
		{"garfo de cavalo", "r3k3/8/8/8/8/8/3N4/4K3 w - - 0 1", ""},
		{"não pega peão envenenado", "4k3/8/8/8/1p6/2q5/8/1Q2K3 w - - 0 1", ""},
		{"escapa da captura", "4k3/8/8/8/8/2p5/1B6/4K3 w - - 0 1", ""},
	}
	for _, c := range cases {
		p := pos(t, c.fen)
		before := eval.Material(p)
		s := New(18)
		r := s.Search(p, Limits{Depth: 6, Nodes: 1_000_000})
		if c.want != "" && r.Move.UCI() != c.want {
			t.Errorf("%s: jogou %s, esperado %s", c.name, r.Move.UCI(), c.want)
		}
		// Depois do lance e da melhor resposta, não pode ter perdido material.
		p.Make(r.Move)
		reply := New(18).Search(p, Limits{Depth: 5, Nodes: 500_000})
		if reply.Move != board.NullMove {
			p.Make(reply.Move)
		}
		if after := eval.Material(p); after < before-50 {
			t.Errorf("%s: %s %s perde material (%d → %d)", c.name, r.Move.UCI(), reply.Move.UCI(), before, after)
		}
	}
}

func TestWindowStaysClose(t *testing.T) {
	p := pos(t, board.StartFEN)
	seen := map[string]bool{}
	for seed := int64(1); seed <= 20; seed++ {
		r := New(16).Search(p, Limits{Depth: 3, Nodes: 50_000, Window: 40, Seed: seed})
		seen[r.Move.UCI()] = true
	}
	if len(seen) < 2 {
		t.Errorf("a janela devia variar a abertura: %v", seen)
	}
	for m := range seen {
		if m == "g1h3" || m == "a2a4" || m == "h2h4" {
			t.Logf("lance fraco sorteado: %s", m)
		}
	}
}

// Aberturas curtas (lances UCI) para partidas automáticas.
var Openings = [][]string{
	{"e2e4", "e7e5"}, {"d2d4", "d7d5"}, {"e2e4", "c7c5"}, {"d2d4", "g8f6"}, {"c2c4", "e7e5"},
	{"g1f3", "d7d5"}, {"e2e4", "e7e6"}, {"e2e4", "c7c6"}, {"d2d4", "f7f5"}, {"c2c4", "c7c5"},
	{"e2e4", "d7d6"}, {"b2b3", "e7e5"}, {"e2e4", "g8f6"}, {"d2d4", "e7e6"}, {"g2g3", "d7d5"},
}

// PlayGame joga uma partida e devolve 1, 0.5 ou 0 para as brancas.
func PlayGame(opening []string, white, black func(*board.Position) board.Move) float64 {
	p, _ := board.ParseFEN(board.StartFEN)
	for _, u := range opening {
		m, err := p.ParseUCI(u)
		if err != nil {
			panic(err)
		}
		p.Make(m)
	}
	for ply := 0; ply < 300; ply++ {
		if o := p.Outcome(); o.Over {
			if o.Draw {
				return 0.5
			}
			if o.Winner == board.White {
				return 1
			}
			return 0
		}
		var m board.Move
		if p.Side() == board.White {
			m = white(p)
		} else {
			m = black(p)
		}
		p.Make(m)
	}
	return 0.5
}

func TestEvalBeatsMaterial(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	full, mat := New(18), New(18)
	mat.Eval = eval.Material
	lim := Limits{Nodes: 30_000}
	fullMove := func(p *board.Position) board.Move { return full.Search(p, lim).Move }
	matMove := func(p *board.Position) board.Move { return mat.Search(p, lim).Move }
	score, n := 0.0, 0
	for _, o := range Openings[:10] {
		score += PlayGame(o, fullMove, matMove)
		score += 1 - PlayGame(o, matMove, fullMove)
		n += 2
	}
	t.Logf("avaliação completa contra só material: %.1f/%d", score, n)
	if score < 0.6*float64(n) {
		t.Errorf("avaliação completa devia ganhar com folga: %.1f/%d", score, n)
	}
}
