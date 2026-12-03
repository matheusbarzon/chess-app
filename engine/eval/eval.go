// Package eval avalia posições em centipawns, do ponto de vista de quem joga.
package eval

import . "chess-app/engine/board"

var (
	mgValue = [6]int{100, 320, 330, 500, 900, 0}
	egValue = [6]int{110, 300, 320, 530, 950, 0}
	phaseW  = [6]int{0, 1, 1, 2, 4, 0}
)

const totalPhase = 24

// Tabelas desenhadas como o tabuleiro visto pelas brancas: primeira linha = fileira 8.
var pst = [6][64]int{
	{ // peão
		0, 0, 0, 0, 0, 0, 0, 0,
		50, 50, 50, 50, 50, 50, 50, 50,
		10, 10, 20, 30, 30, 20, 10, 10,
		5, 5, 10, 25, 25, 10, 5, 5,
		0, 0, 0, 20, 20, 0, 0, 0,
		5, -5, -10, 0, 0, -10, -5, 5,
		5, 10, 10, -20, -20, 10, 10, 5,
		0, 0, 0, 0, 0, 0, 0, 0,
	},
	{ // cavalo
		-50, -40, -30, -30, -30, -30, -40, -50,
		-40, -20, 0, 0, 0, 0, -20, -40,
		-30, 0, 10, 15, 15, 10, 0, -30,
		-30, 5, 15, 20, 20, 15, 5, -30,
		-30, 0, 15, 20, 20, 15, 0, -30,
		-30, 5, 10, 15, 15, 10, 5, -30,
		-40, -20, 0, 5, 5, 0, -20, -40,
		-50, -40, -30, -30, -30, -30, -40, -50,
	},
	{ // bispo
		-20, -10, -10, -10, -10, -10, -10, -20,
		-10, 0, 0, 0, 0, 0, 0, -10,
		-10, 0, 5, 10, 10, 5, 0, -10,
		-10, 5, 5, 10, 10, 5, 5, -10,
		-10, 0, 10, 10, 10, 10, 0, -10,
		-10, 10, 10, 10, 10, 10, 10, -10,
		-10, 5, 0, 0, 0, 0, 5, -10,
		-20, -10, -10, -10, -10, -10, -10, -20,
	},
	{ // torre
		0, 0, 0, 0, 0, 0, 0, 0,
		5, 10, 10, 10, 10, 10, 10, 5,
		-5, 0, 0, 0, 0, 0, 0, -5,
		-5, 0, 0, 0, 0, 0, 0, -5,
		-5, 0, 0, 0, 0, 0, 0, -5,
		-5, 0, 0, 0, 0, 0, 0, -5,
		-5, 0, 0, 0, 0, 0, 0, -5,
		0, 0, 0, 5, 5, 0, 0, 0,
	},
	{ // dama
		-20, -10, -10, -5, -5, -10, -10, -20,
		-10, 0, 0, 0, 0, 0, 0, -10,
		-10, 0, 5, 5, 5, 5, 0, -10,
		-5, 0, 5, 5, 5, 5, 0, -5,
		0, 0, 5, 5, 5, 5, 0, -5,
		-10, 5, 5, 5, 5, 5, 0, -10,
		-10, 0, 5, 0, 0, 0, 0, -10,
		-20, -10, -10, -5, -5, -10, -10, -20,
	},
	{ // rei, meio-jogo
		-30, -40, -40, -50, -50, -40, -40, -30,
		-30, -40, -40, -50, -50, -40, -40, -30,
		-30, -40, -40, -50, -50, -40, -40, -30,
		-30, -40, -40, -50, -50, -40, -40, -30,
		-20, -30, -30, -40, -40, -30, -30, -20,
		-10, -20, -20, -20, -20, -20, -20, -10,
		20, 20, 0, 0, 0, 0, 20, 20,
		20, 30, 10, 0, 0, 10, 30, 20,
	},
}

var kingEg = [64]int{
	-50, -40, -30, -20, -20, -30, -40, -50,
	-30, -20, -10, 0, 0, -10, -20, -30,
	-30, -10, 20, 30, 30, 20, -10, -30,
	-30, -10, 30, 40, 40, 30, -10, -30,
	-30, -10, 30, 40, 40, 30, -10, -30,
	-30, -10, 20, 30, 30, 20, -10, -30,
	-30, -30, 0, 0, 0, 0, -30, -30,
	-50, -30, -30, -30, -30, -30, -30, -50,
}

// Peão no final: vale mais quanto mais avançado (por fileira relativa).
var pawnEgRank = [8]int{0, 0, 5, 10, 20, 35, 60, 0}

var (
	passedMg = [8]int{0, 5, 10, 15, 25, 40, 60, 0}
	passedEg = [8]int{0, 10, 20, 35, 60, 90, 130, 0}
	mobMg    = [6]int{0, 4, 4, 2, 1, 0}
	mobEg    = [6]int{0, 4, 4, 4, 2, 0}
)

const tempo = 10

// Máscaras de peão passado e colunas vizinhas.
var (
	passedMask [2][64]Bitboard
	adjFiles   [8]Bitboard
)

func init() {
	for f := 0; f < 8; f++ {
		if f > 0 {
			adjFiles[f] |= FileBB(f - 1)
		}
		if f < 7 {
			adjFiles[f] |= FileBB(f + 1)
		}
	}
	for s := 0; s < 64; s++ {
		f, r := s&7, s>>3
		span := FileBB(f) | adjFiles[f]
		for rr := r + 1; rr < 8; rr++ {
			passedMask[White][s] |= span & RankBB(rr)
		}
		for rr := r - 1; rr >= 0; rr-- {
			passedMask[Black][s] |= span & RankBB(rr)
		}
	}
}

func idx(c Color, s Square) int {
	if c == White {
		return int(s) ^ 56
	}
	return int(s)
}

func relRank(c Color, s Square) int {
	if c == White {
		return s.Rank()
	}
	return 7 - s.Rank()
}

// Evaluate devolve a avaliação completa.
func Evaluate(p *Position) int {
	var mg, eg [2]int
	phase := 0
	all := p.All()
	for c := White; c <= Black; c++ {
		them := c.Other()
		own := p.Occupied(c)
		for t := Pawn; t <= King; t++ {
			for b := p.Pieces(c, t); b != 0; {
				s := b.Pop()
				i := idx(c, s)
				mg[c] += mgValue[t] + pst[t][i]
				switch t {
				case King:
					eg[c] += kingEg[i]
				case Pawn:
					eg[c] += egValue[t] + pawnEgRank[relRank(c, s)]
				default:
					eg[c] += egValue[t] + pst[t][i]
				}
				phase += phaseW[t]
				var att Bitboard
				switch t {
				case Knight:
					att = KnightAttacks(s)
				case Bishop:
					att = BishopAttacks(s, all)
				case Rook:
					att = RookAttacks(s, all)
				case Queen:
					att = QueenAttacks(s, all)
				}
				if att != 0 {
					n := (att &^ own).Count()
					mg[c] += mobMg[t] * (n - 4)
					eg[c] += mobEg[t] * (n - 4)
				}
			}
		}

		pawns, enemyPawns := p.Pieces(c, Pawn), p.Pieces(them, Pawn)
		for f := 0; f < 8; f++ {
			n := (pawns & FileBB(f)).Count()
			if n > 1 {
				mg[c] -= 10 * (n - 1)
				eg[c] -= 20 * (n - 1)
			}
			if n > 0 && pawns&adjFiles[f] == 0 {
				mg[c] -= 10 * n
				eg[c] -= 15 * n
			}
		}
		for b := pawns; b != 0; {
			s := b.Pop()
			if passedMask[c][s]&enemyPawns == 0 {
				r := relRank(c, s)
				mg[c] += passedMg[r]
				eg[c] += passedEg[r]
			}
		}

		if p.Pieces(c, Bishop).Count() >= 2 {
			mg[c] += 30
			eg[c] += 50
		}
		for b := p.Pieces(c, Rook); b != 0; {
			f := FileBB(b.Pop().File())
			switch {
			case f&(pawns|enemyPawns) == 0:
				mg[c] += 20
				eg[c] += 10
			case f&pawns == 0:
				mg[c] += 10
				eg[c] += 5
			}
		}

		// Escudo de peões do rei (só no meio-jogo).
		k := p.KingSq(c)
		if relRank(c, k) <= 1 && (k.File() <= 2 || k.File() >= 5) {
			span := FileBB(k.File()) | adjFiles[k.File()]
			r1, r2 := k.Rank()+1, k.Rank()+2
			if c == Black {
				r1, r2 = k.Rank()-1, k.Rank()-2
			}
			if r1 >= 0 && r1 < 8 {
				mg[c] += 10 * (pawns & span & RankBB(r1)).Count()
			}
			if r2 >= 0 && r2 < 8 {
				mg[c] += 5 * (pawns & span & RankBB(r2)).Count()
			}
		}
	}
	if phase > totalPhase {
		phase = totalPhase
	}
	us, them := p.Side(), p.Side().Other()
	m := mg[us] - mg[them]
	e := eg[us] - eg[them]
	return (m*phase+e*(totalPhase-phase))/totalPhase + tempo
}

// Material conta só as peças (para comparar nos testes).
func Material(p *Position) int {
	s := 0
	for t := Pawn; t < King; t++ {
		s += mgValue[t] * (p.Pieces(p.Side(), t).Count() - p.Pieces(p.Side().Other(), t).Count())
	}
	return s
}
