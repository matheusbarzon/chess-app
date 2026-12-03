// Package search: negamax alpha-beta (PVS) com aprofundamento iterativo,
// limitado por nós avaliados para jogar igual em qualquer aparelho.
package search

import (
	"math/rand"

	"chess-app/engine/board"
	"chess-app/engine/eval"
)

const (
	Inf    = 32000
	Mate   = 31000
	MaxPly = 100
	// Placares acima disso são mate em N.
	MateBound = Mate - MaxPly
)

type Limits struct {
	Depth  int    // 0 = livre (só o limite de nós para)
	Nodes  uint64 // 0 = sem limite
	Window int    // sorteia entre lances até Window centipawns piores que o melhor
	Seed   int64
}

type Result struct {
	Move  board.Move
	Score int // centipawns, do ponto de vista de quem joga
	Depth int
	Nodes uint64
	PV    []board.Move
}

// IsMate diz se o placar é mate; MateIn devolve em quantos lances (negativo = tomando mate).
func IsMate(score int) bool { return score > MateBound || score < -MateBound }

func MateIn(score int) int {
	if score > MateBound {
		return (Mate - score + 1) / 2
	}
	if score < -MateBound {
		return -(Mate + score + 1) / 2
	}
	return 0
}

const (
	boundExact = iota + 1
	boundLower
	boundUpper
)

type ttEntry struct {
	key   uint64
	move  board.Move
	score int16
	depth int8
	bound uint8
}

type Searcher struct {
	Eval func(*board.Position) int

	tt       []ttEntry
	mask     uint64
	killers  [MaxPly + 1][2]board.Move
	history  [2][64][64]int32
	nodes    uint64
	maxNodes uint64
	stop     bool
	canStop  bool
}

// New cria um buscador com tabela de transposição de 2^bits entradas (16 bytes cada).
func New(bits uint) *Searcher {
	s := &Searcher{Eval: eval.Evaluate}
	s.tt = make([]ttEntry, 1<<bits)
	s.mask = 1<<bits - 1
	return s
}

func (s *Searcher) Clear() {
	clear(s.tt)
	s.history = [2][64][64]int32{}
}

type rootMove struct {
	move  board.Move
	score int
}

func (s *Searcher) Search(p *board.Position, lim Limits) Result {
	s.nodes, s.stop, s.canStop = 0, false, false
	s.maxNodes = lim.Nodes
	if s.maxNodes == 0 {
		s.maxNodes = ^uint64(0)
	}
	maxDepth := lim.Depth
	if maxDepth <= 0 || maxDepth > MaxPly-10 {
		maxDepth = MaxPly - 10
	}
	s.killers = [MaxPly + 1][2]board.Move{}
	for c := range s.history {
		for f := range s.history[c] {
			for t := range s.history[c][f] {
				s.history[c][f][t] /= 8
			}
		}
	}

	legal := p.LegalMoves()
	if len(legal) == 0 {
		return Result{}
	}
	moves := make([]rootMove, len(legal))
	for i, m := range legal {
		moves[i].move = m
	}
	if e := s.probe(p.Hash()); e != nil {
		for i := range moves {
			if moves[i].move == e.move {
				moves[0], moves[i] = moves[i], moves[0]
			}
		}
	}

	var best Result
	var final []rootMove
	for d := 1; d <= maxDepth; d++ {
		score, ok := s.root(p, moves, d, lim.Window)
		if !ok {
			break
		}
		best = Result{Move: moves[0].move, Score: score, Depth: d}
		final = append(final[:0], moves...)
		s.canStop = true
		if s.nodes >= s.maxNodes {
			break
		}
		// Mate garantido dentro do horizonte: não precisa ir mais fundo.
		if IsMate(score) && d > 2*abs(MateIn(score))+2 {
			break
		}
	}
	best.Nodes = s.nodes
	if lim.Window > 0 && len(final) > 1 && !IsMate(best.Score) {
		best.Move, best.Score = pick(final, best.Score, lim.Window, lim.Seed)
	}
	best.PV = s.pv(p, best.Move)
	return best
}

// Sorteio com peso maior para lances mais próximos do melhor.
func pick(moves []rootMove, top, window int, seed int64) (board.Move, int) {
	rng := rand.New(rand.NewSource(seed))
	total := 0
	for _, m := range moves {
		if m.score >= top-window {
			total += window + 1 - (top - m.score)
		}
	}
	r := rng.Intn(total)
	for _, m := range moves {
		if m.score >= top-window {
			r -= window + 1 - (top - m.score)
			if r < 0 {
				return m.move, m.score
			}
		}
	}
	return moves[0].move, top
}

// root busca todos os lances da raiz e deixa o melhor em moves[0].
// Com janela, cada lance é buscado com alpha = melhor - janela, para ter o placar exato dos candidatos.
func (s *Searcher) root(p *board.Position, moves []rootMove, depth, window int) (int, bool) {
	alpha, beta := -Inf, Inf
	bestScore := -Inf
	for i := range moves {
		m := moves[i].move
		p.Make(m)
		var score int
		if window > 0 {
			a := -Inf
			if bestScore > -Inf {
				a = bestScore - window - 1
			}
			score = -s.negamax(p, depth-1, -beta, -a, 1, true)
		} else if i == 0 {
			score = -s.negamax(p, depth-1, -beta, -alpha, 1, true)
		} else {
			score = -s.negamax(p, depth-1, -alpha-1, -alpha, 1, true)
			if score > alpha && !s.stop {
				score = -s.negamax(p, depth-1, -beta, -alpha, 1, true)
			}
		}
		p.Unmake()
		if s.stop {
			return 0, false
		}
		moves[i].score = score
		if score > bestScore {
			bestScore = score
			if score > alpha {
				alpha = score
			}
			// Leva o melhor para a frente, mantendo a ordem do resto.
			mv := moves[i]
			copy(moves[1:i+1], moves[:i])
			moves[0] = mv
		}
	}
	s.store(p.Hash(), moves[0].move, bestScore, depth, boundExact, 0)
	return bestScore, true
}

func (s *Searcher) probe(key uint64) *ttEntry {
	e := &s.tt[key&s.mask]
	if e.key == key && e.bound != 0 {
		return e
	}
	return nil
}

func (s *Searcher) store(key uint64, m board.Move, score, depth, bound, ply int) {
	e := &s.tt[key&s.mask]
	if e.key == key && int(e.depth) > depth && bound != boundExact {
		return
	}
	// Mate guardado como distância a partir deste nó.
	if score > MateBound {
		score += ply
	} else if score < -MateBound {
		score -= ply
	}
	if m == board.NullMove && e.key == key {
		m = e.move
	}
	*e = ttEntry{key: key, move: m, score: int16(score), depth: int8(depth), bound: uint8(bound)}
}

func (s *Searcher) tick() bool {
	s.nodes++
	if s.canStop && s.nodes >= s.maxNodes {
		s.stop = true
	}
	return s.stop
}

func (s *Searcher) negamax(p *board.Position, depth, alpha, beta, ply int, allowNull bool) int {
	if p.Halfmove() >= 100 || p.IsRepetition() || p.InsufficientMaterial() {
		return 0
	}
	inCheck := p.InCheck()
	if inCheck {
		depth++
	}
	if depth <= 0 || ply >= MaxPly {
		return s.quiesce(p, alpha, beta, ply)
	}
	if s.tick() {
		return 0
	}
	// Poda pela distância do mate.
	if a := -Mate + ply; alpha < a {
		alpha = a
	}
	if b := Mate - ply; beta > b {
		beta = b
	}
	if alpha >= beta {
		return alpha
	}

	pvNode := beta-alpha > 1
	ttMove := board.NullMove
	if e := s.probe(p.Hash()); e != nil {
		ttMove = e.move
		if !pvNode && int(e.depth) >= depth {
			sc := int(e.score)
			if sc > MateBound {
				sc -= ply
			} else if sc < -MateBound {
				sc += ply
			}
			switch {
			case e.bound == boundExact,
				e.bound == boundLower && sc >= beta,
				e.bound == boundUpper && sc <= alpha:
				return sc
			}
		}
	}

	us := p.Side()
	if !pvNode && !inCheck && allowNull && depth >= 3 && hasPieces(p, us) && s.Eval(p) >= beta {
		r := 2 + depth/6
		p.MakeNull()
		score := -s.negamax(p, depth-1-r, -beta, -beta+1, ply+1, false)
		p.UnmakeNull()
		if s.stop {
			return 0
		}
		if score >= beta && score < MateBound {
			return beta
		}
	}

	var list board.MoveList
	p.GenMoves(&list, false)
	scores := s.order(p, &list, ttMove, ply)

	origAlpha := alpha
	best, bestMove := -Inf, board.NullMove
	legal := 0
	for i := 0; i < list.N; i++ {
		m := nextBest(&list, &scores, i)
		if !p.MakeLegal(m) {
			continue
		}
		legal++
		quiet := !m.IsCapture() && !m.IsPromo()
		givesCheck := p.InCheck()
		var score int
		if legal == 1 {
			score = -s.negamax(p, depth-1, -beta, -alpha, ply+1, true)
		} else {
			r := 0
			if depth >= 3 && legal > 3 && quiet && !inCheck && !givesCheck && m != s.killers[ply][0] && m != s.killers[ply][1] {
				r = 1
				if legal > 8 && depth >= 5 {
					r = 2
				}
			}
			score = -s.negamax(p, depth-1-r, -alpha-1, -alpha, ply+1, true)
			if score > alpha && r > 0 && !s.stop {
				score = -s.negamax(p, depth-1, -alpha-1, -alpha, ply+1, true)
			}
			if score > alpha && score < beta && !s.stop {
				score = -s.negamax(p, depth-1, -beta, -alpha, ply+1, true)
			}
		}
		p.Unmake()
		if s.stop {
			return 0
		}
		if score > best {
			best, bestMove = score, m
			if score > alpha {
				alpha = score
				if score >= beta {
					if quiet {
						if s.killers[ply][0] != m {
							s.killers[ply][1] = s.killers[ply][0]
							s.killers[ply][0] = m
						}
						h := &s.history[us][m.From()][m.To()]
						*h += int32(depth * depth)
						if *h > 1<<20 {
							*h /= 2
						}
					}
					break
				}
			}
		}
	}
	if legal == 0 {
		if inCheck {
			return -Mate + ply
		}
		return 0
	}
	bound := boundExact
	switch {
	case best >= beta:
		bound = boundLower
	case best <= origAlpha:
		bound = boundUpper
	}
	s.store(p.Hash(), bestMove, best, depth, bound, ply)
	return best
}

func (s *Searcher) quiesce(p *board.Position, alpha, beta, ply int) int {
	if s.tick() {
		return 0
	}
	stand := s.Eval(p)
	if ply >= MaxPly || stand >= beta {
		return stand
	}
	if stand > alpha {
		alpha = stand
	}
	var list board.MoveList
	p.GenMoves(&list, true)
	scores := s.order(p, &list, board.NullMove, ply)
	for i := 0; i < list.N; i++ {
		m := nextBest(&list, &scores, i)
		// Poda delta: nem ganhando a peça chega perto de alpha.
		if !m.IsPromo() && stand+pieceValue[victim(p, m)]+200 < alpha {
			continue
		}
		if !p.MakeLegal(m) {
			continue
		}
		score := -s.quiesce(p, -beta, -alpha, ply+1)
		p.Unmake()
		if s.stop {
			return 0
		}
		if score > alpha {
			alpha = score
			if score >= beta {
				return score
			}
		}
	}
	return alpha
}

var pieceValue = [7]int{100, 320, 330, 500, 900, 0, 0}

func victim(p *board.Position, m board.Move) board.PieceType {
	if m.Flag() == board.FlagEP {
		return board.Pawn
	}
	return p.At(m.To()).Type()
}

func (s *Searcher) order(p *board.Position, l *board.MoveList, ttMove board.Move, ply int) [256]int32 {
	var sc [256]int32
	us := p.Side()
	for i := 0; i < l.N; i++ {
		m := l.Moves[i]
		switch {
		case m == ttMove:
			sc[i] = 1 << 30
		case m.IsCapture():
			v := victim(p, m)
			a := p.At(m.From()).Type()
			sc[i] = 1<<28 + int32(v)*16 - int32(a)
			if m.Promo() == board.Queen {
				sc[i] += 1 << 27
			}
		case m.Promo() == board.Queen:
			sc[i] = 1<<28 + 100
		case m.IsPromo():
			sc[i] = -1 << 20
		case m == s.killers[ply][0]:
			sc[i] = 1 << 26
		case m == s.killers[ply][1]:
			sc[i] = 1<<26 - 1
		default:
			sc[i] = s.history[us][m.From()][m.To()]
		}
	}
	return sc
}

// nextBest traz o lance de maior nota para a posição i (ordenação por seleção).
func nextBest(l *board.MoveList, sc *[256]int32, i int) board.Move {
	best := i
	for j := i + 1; j < l.N; j++ {
		if sc[j] > sc[best] {
			best = j
		}
	}
	l.Moves[i], l.Moves[best] = l.Moves[best], l.Moves[i]
	sc[i], sc[best] = sc[best], sc[i]
	return l.Moves[i]
}

func hasPieces(p *board.Position, c board.Color) bool {
	return p.Pieces(c, board.Knight)|p.Pieces(c, board.Bishop)|p.Pieces(c, board.Rook)|p.Pieces(c, board.Queen) != 0
}

// pv segue a tabela de transposição a partir do lance escolhido.
func (s *Searcher) pv(p *board.Position, first board.Move) []board.Move {
	if first == board.NullMove {
		return nil
	}
	q := p.Clone()
	out := []board.Move{first}
	q.Make(first)
	seen := map[uint64]bool{q.Hash(): true}
	for len(out) < 12 {
		e := s.probe(q.Hash())
		if e == nil || e.move == board.NullMove {
			break
		}
		ok := false
		for _, m := range q.LegalMoves() {
			if m == e.move {
				ok = true
			}
		}
		if !ok {
			break
		}
		q.Make(e.move)
		if seen[q.Hash()] {
			break
		}
		seen[q.Hash()] = true
		out = append(out, e.move)
	}
	return out
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
