package main

import (
	"testing"
	"time"
)

func TestPlayAndState(t *testing.T) {
	st, err := Play(GameReq{}, "e2e4")
	if err != nil {
		t.Fatal(err)
	}
	if st.Board[3][4] != "P" || st.Board[1][4] != "" || st.ToMove != "black" || st.SAN[0] != "e4" {
		t.Fatalf("estado errado: %+v", st)
	}
	if len(st.Legal) != 20 {
		t.Fatalf("pretas deviam ter 20 lances, têm %d", len(st.Legal))
	}
	if _, err := Play(GameReq{Moves: []string{"e2e4"}}, "e2e4"); err == nil {
		t.Fatal("lance ilegal devia falhar")
	}
}

func TestEndings(t *testing.T) {
	st, err := GetState(GameReq{Moves: []string{"f2f3", "e7e5", "g2g4", "d8h4"}})
	if err != nil {
		t.Fatal(err)
	}
	if !st.Over || st.Winner != "black" || st.Reason != "checkmate" || st.SAN[3] != "Qh4#" {
		t.Fatalf("mate do louco: %+v", st)
	}
	st, err = GetState(GameReq{Moves: []string{"g1f3", "g8f6", "f3g1", "f6g8", "g1f3", "g8f6", "f3g1", "f6g8"}})
	if err != nil || !st.Over || st.Reason != "repetition" || st.Winner != "draw" {
		t.Fatalf("repetição: %+v %v", st, err)
	}
}

func TestFromSAN(t *testing.T) {
	st, err := FromSAN("", []string{"e4", "e5", "Nf3", "Nc6", "Bb5", "a6", "Ba4", "Nf6", "O-O", "Be7"})
	if err != nil {
		t.Fatal(err)
	}
	if st.Moves[8] != "e1g1" || st.Board[0][6] != "K" || st.Board[0][5] != "R" {
		t.Fatalf("roque: %v", st.Moves)
	}
}

func TestBotGame(t *testing.T) {
	req := GameReq{}
	for ply := 0; ply < 300; ply++ {
		level := 1 + ply%2*4
		r, err := BestMove(req, level, int64(ply+1))
		if err != nil {
			t.Fatalf("lance %d: %v", ply, err)
		}
		req.Moves = r.State.Moves
		if r.State.Over {
			t.Logf("%s por %s depois de %d lances", r.State.Winner, r.State.Reason, len(req.Moves))
			break
		}
	}
	e, err := Evaluate(GameReq{}, 20_000)
	if err != nil {
		t.Fatal(err)
	}
	if e.Best == "" || e.Score < -100 || e.Score > 100 {
		t.Fatalf("avaliação inicial estranha: %+v", e)
	}
}

func TestEvaluateMate(t *testing.T) {
	e, err := Evaluate(GameReq{FEN: "kbK5/pp6/1P6/8/8/8/8/R7 w - - 0 1"}, 200_000)
	if err != nil {
		t.Fatal(err)
	}
	if e.Mate != 2 || e.Best != "a1a6" || e.BestSAN != "Ra6" {
		t.Fatalf("mate em 2: %+v", e)
	}
}

func TestLevelSpeed(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	req := GameReq{Moves: []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1b5", "a7a6"}}
	for l := 1; l <= len(Levels); l++ {
		start := time.Now()
		r, err := BestMove(req, l, 7)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("nível %2d: %-6s %v", l, r.SAN, time.Since(start).Round(time.Millisecond))
	}
	for _, n := range []uint64{100_000, 200_000, 300_000} {
		start := time.Now()
		e, _ := Evaluate(req, n)
		t.Logf("análise %d nós: prof. %d, %v", n, e.Depth, time.Since(start).Round(time.Millisecond))
	}
}
