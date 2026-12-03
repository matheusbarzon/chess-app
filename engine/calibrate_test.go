package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"chess-app/engine/board"
	"chess-app/engine/search"
)

// Aberturas curtas para não repetir partidas.
var openings = [][]string{
	{"e2e4", "e7e5", "g1f3", "b8c6"}, {"e2e4", "e7e5", "g1f3", "g8f6"}, {"e2e4", "e7e5", "f1c4", "g8f6"},
	{"e2e4", "c7c5", "g1f3", "d7d6"}, {"e2e4", "c7c5", "g1f3", "b8c6"}, {"e2e4", "c7c5", "b1c3", "b8c6"},
	{"e2e4", "e7e6", "d2d4", "d7d5"}, {"e2e4", "c7c6", "d2d4", "d7d5"}, {"e2e4", "d7d5", "e4d5", "d8d5"},
	{"e2e4", "d7d6", "d2d4", "g8f6"}, {"e2e4", "g8f6", "e4e5", "f6d5"}, {"e2e4", "g7g6", "d2d4", "f8g7"},
	{"d2d4", "d7d5", "c2c4", "e7e6"}, {"d2d4", "d7d5", "c2c4", "c7c6"}, {"d2d4", "d7d5", "c2c4", "d5c4"},
	{"d2d4", "g8f6", "c2c4", "e7e6"}, {"d2d4", "g8f6", "c2c4", "g7g6"}, {"d2d4", "g8f6", "g1f3", "d7d5"},
	{"d2d4", "f7f5", "g2g3", "g8f6"}, {"d2d4", "e7e6", "c2c4", "f8b4"}, {"d2d4", "d7d5", "c1f4", "g8f6"},
	{"c2c4", "e7e5", "b1c3", "g8f6"}, {"c2c4", "c7c5", "g1f3", "b8c6"}, {"c2c4", "g8f6", "b1c3", "e7e6"},
	{"g1f3", "d7d5", "g2g3", "g8f6"}, {"g1f3", "g8f6", "c2c4", "b7b6"}, {"g2g3", "d7d5", "f1g2", "e7e5"},
	{"b2b3", "e7e5", "c1b2", "b8c6"}, {"f2f4", "d7d5", "g1f3", "g8f6"}, {"e2e4", "b7b6", "d2d4", "c8b7"},
	{"e2e4", "e7e5", "d2d4", "e5d4"}, {"e2e4", "e7e5", "b1c3", "g8f6"}, {"e2e4", "c7c5", "c2c3", "g8f6"},
	{"e2e4", "c7c5", "d2d4", "c5d4"}, {"e2e4", "e7e6", "d2d3", "d7d5"}, {"e2e4", "c7c6", "b1c3", "d7d5"},
	{"d2d4", "g8f6", "c1g5", "e7e6"}, {"d2d4", "c7c5", "d4d5", "e7e5"}, {"d2d4", "b8c6", "c2c4", "e7e5"},
	{"c2c4", "e7e6", "g1f3", "d7d5"}, {"g1f3", "c7c5", "e2e4", "e7e6"}, {"e2e3", "e7e5", "d2d4", "e5d4"},
	{"b1c3", "d7d5", "e2e4", "d5d4"}, {"e2e4", "a7a6", "d2d4", "b7b5"}, {"d2d4", "e7e5", "d4e5", "b8c6"},
	{"e2e4", "e7e5", "g1f3", "d7d6"}, {"e2e4", "e7e5", "f2f4", "e5f4"}, {"d2d4", "d7d5", "e2e3", "g8f6"},
	{"c2c4", "c7c6", "d2d4", "d7d5"}, {"g2g3", "g7g6", "f1g2", "f8g7"},
}

// CALIBRATE=1 GAMES=50 go test -run Calibrate -v -timeout 0
// Joga cada nível contra o seguinte, com as duas cores, a partir das aberturas.
func TestCalibrate(t *testing.T) {
	if os.Getenv("CALIBRATE") == "" {
		t.Skip("defina CALIBRATE=1")
	}
	games := envInt("GAMES", 50)
	from, to := envInt("FROM", 1), envInt("TO", len(Levels)-1)

	type job struct{ low, game int }
	type res struct {
		job
		high float64
		time [2]time.Duration
		n    [2]int
	}
	jobs := make(chan job)
	results := make(chan res)
	var wg sync.WaitGroup
	for w := 0; w < envInt("WORKERS", 7); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				r := res{job: j}
				r.high, r.time, r.n = playMatch(j.low, j.game%2 == 0, openings[(j.game/2)%len(openings)], int64(j.game*7919+j.low*31+1))
				results <- r
			}
		}()
	}
	go func() {
		for low := from; low <= to; low++ {
			for g := 0; g < games; g++ {
				jobs <- job{low, g}
			}
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	score := map[int]float64{}
	count := map[int]int{}
	tm := map[int]time.Duration{}
	mv := map[int]int{}
	for r := range results {
		score[r.low] += r.high
		count[r.low]++
		for i, l := range []int{r.low, r.low + 1} {
			tm[l] += r.time[i]
			mv[l] += r.n[i]
		}
	}
	var b strings.Builder
	b.WriteString("\nnível    pontos do mais forte\n")
	for low := from; low <= to; low++ {
		fmt.Fprintf(&b, "%2d vs %-2d %5.1f/%-3d = %3.0f%%\n", low+1, low, score[low], count[low], 100*score[low]/float64(count[low]))
	}
	b.WriteString("\ntempo médio por lance (nativo):\n")
	for l := from; l <= to+1; l++ {
		if mv[l] > 0 {
			fmt.Fprintf(&b, "nível %2d: %v\n", l, (tm[l] / time.Duration(mv[l])).Round(time.Microsecond*100))
		}
	}
	t.Log(b.String())
}

// Devolve a pontuação do nível mais alto (1, 0.5 ou 0), tempo e lances de [baixo, alto].
func playMatch(low int, highWhite bool, opening []string, seed int64) (float64, [2]time.Duration, [2]int) {
	rng := rand.New(rand.NewSource(seed))
	bots := [2]*search.Searcher{search.New(18), search.New(18)}
	lv := [2]Level{Levels[low-1], Levels[low]}
	var elapsed [2]time.Duration
	var moves [2]int
	p, _ := board.ParseFEN(board.StartFEN)
	for _, u := range opening {
		m, _ := p.ParseUCI(u)
		p.Make(m)
	}
	for ply := 0; ply < 400; ply++ {
		if o := p.Outcome(); o.Over {
			switch {
			case o.Draw:
				return 0.5, elapsed, moves
			case (o.Winner == board.White) == highWhite:
				return 1, elapsed, moves
			default:
				return 0, elapsed, moves
			}
		}
		idx := 0
		if (p.Side() == board.White) == highWhite {
			idx = 1
		}
		l := lv[idx]
		start := time.Now()
		r := bots[idx].Search(p, search.Limits{Depth: l.Depth, Nodes: l.Nodes, Window: l.Window, Seed: rng.Int63()})
		elapsed[idx] += time.Since(start)
		moves[idx]++
		p.Make(r.Move)
	}
	return 0.5, elapsed, moves
}

func envInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return v
	}
	return def
}
