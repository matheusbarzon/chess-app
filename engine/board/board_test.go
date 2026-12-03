package board

import (
	"testing"
	"time"
)

func TestPerft(t *testing.T) {
	cases := []struct {
		name  string
		fen   string
		depth int
		want  uint64
	}{
		{"inicial", StartFEN, 5, 4_865_609},
		{"kiwipete", "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 4, 4_085_603},
		{"en passant", "8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1", 5, 674_624},
		{"promoção", "r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1", 4, 422_333},
		{"posição 5", "rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8", 3, 62_379},
		{"posição 6", "r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10", 4, 3_894_594},
	}
	for _, c := range cases {
		if testing.Short() && c.want > 1_000_000 {
			continue
		}
		p, err := ParseFEN(c.fen)
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		if got := p.Perft(c.depth); got != c.want {
			t.Errorf("%s d%d: %d, esperado %d", c.name, c.depth, got, c.want)
		}
		if p.FEN() != c.fen && c.name != "inicial" {
			t.Logf("FEN normalizada: %s", p.FEN())
		}
		t.Logf("%s d%d em %v", c.name, c.depth, time.Since(start).Round(time.Millisecond))
	}
}

func TestFENRoundTrip(t *testing.T) {
	for _, fen := range []string{StartFEN, "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1"} {
		p, err := ParseFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		if p.FEN() != fen {
			t.Errorf("%s -> %s", fen, p.FEN())
		}
	}
}

func TestHashIncremental(t *testing.T) {
	p, _ := ParseFEN("r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1")
	var walk func(d int)
	walk = func(d int) {
		q, err := ParseFEN(p.FEN())
		if err != nil {
			t.Fatal(err)
		}
		if q.Hash() != p.Hash() {
			t.Fatalf("hash diverge em %s", p.FEN())
		}
		if d == 0 {
			return
		}
		for _, m := range p.LegalMoves() {
			p.Make(m)
			walk(d - 1)
			p.Unmake()
		}
	}
	walk(3)
}

func TestSANRoundTrip(t *testing.T) {
	p, _ := ParseFEN("r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1")
	var walk func(d int)
	walk = func(d int) {
		if d == 0 {
			return
		}
		for _, m := range p.LegalMoves() {
			san := p.SAN(m)
			got, err := p.ParseSAN(san)
			if err != nil || got != m {
				t.Fatalf("%s: SAN %s -> %v (%v)", p.FEN(), san, got, err)
			}
			p.Make(m)
			walk(d - 1)
			p.Unmake()
		}
	}
	walk(3)
}

func play(t *testing.T, fen string, sans ...string) *Position {
	t.Helper()
	p, err := ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sans {
		m, err := p.ParseSAN(s)
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		p.Make(m)
	}
	return p
}

func TestOutcomes(t *testing.T) {
	cases := []struct {
		name   string
		p      *Position
		reason string
	}{
		{"mate do pastor", play(t, StartFEN, "e4", "e5", "Bc4", "Nc6", "Qh5", "Nf6", "Qxf7#"), "checkmate"},
		{"afogamento", play(t, "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1"), "stalemate"},
		{"repetição", play(t, StartFEN, "Nf3", "Nf6", "Ng1", "Ng8", "Nf3", "Nf6", "Ng1", "Ng8"), "repetition"},
		{"50 lances", play(t, "8/8/4k3/8/8/4K3/8/R7 w - - 99 80", "Ra2"), "fifty"},
		{"material", play(t, "8/8/4k3/8/8/4K3/8/4B3 w - - 0 1"), "material"},
		{"bispos da mesma cor", play(t, "8/8/4k3/2b5/8/4K3/8/4B3 w - - 0 1"), "material"},
	}
	for _, c := range cases {
		if o := c.p.Outcome(); !o.Over || o.Reason != c.reason {
			t.Errorf("%s: %+v", c.name, o)
		}
	}
	if o := play(t, "8/8/4k3/8/8/4K3/8/2n1B3 w - - 0 1").Outcome(); o.Over {
		t.Errorf("bispo contra cavalo não é material insuficiente: %+v", o)
	}
}

func TestSANFormat(t *testing.T) {
	p := play(t, StartFEN, "e4", "d5", "exd5", "Qxd5", "Nc3", "Qa5", "d4", "Nf6", "Nf3", "Bf5", "Bc4", "e6", "O-O")
	if p.SAN(mustUCI(t, p, "b8d7")) != "Nbd7" {
		t.Error("desambiguação por coluna")
	}
	q := play(t, "4k3/P7/8/8/8/8/8/4K3 w - - 0 1")
	if s := q.SAN(mustUCI(t, q, "a7a8q")); s != "a8=Q+" {
		t.Errorf("promoção: %s", s)
	}
}

func mustUCI(t *testing.T, p *Position, s string) Move {
	m, err := p.ParseUCI(s)
	if err != nil {
		t.Fatal(err)
	}
	return m
}
