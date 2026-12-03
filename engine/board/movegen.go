package board

type MoveList struct {
	Moves [256]Move
	N     int
}

func (l *MoveList) add(m Move) { l.Moves[l.N] = m; l.N++ }

func (l *MoveList) addPromos(from, to Square, capture, queenOnly bool) {
	base := FlagPromo
	if capture {
		base = FlagPromoCap
	}
	if queenOnly {
		l.add(NewMove(from, to, base+3))
		return
	}
	for i := 3; i >= 0; i-- {
		l.add(NewMove(from, to, base+i))
	}
}

// GenMoves gera lances pseudo-legais. Com noisy, só capturas e promoções a dama.
func (p *Position) GenMoves(l *MoveList, noisy bool) {
	us, them := p.side, p.side^1
	own, enemy := p.occ[us], p.occ[them]
	all := own | enemy
	targets := ^own
	if noisy {
		targets = enemy
	}

	pawns := p.pieces[us][Pawn]
	var single, double Bitboard
	dir := Square(8)
	promoRank := Rank8
	if us == White {
		single = (pawns << 8) &^ all
		double = ((single & RankBB(2)) << 8) &^ all
	} else {
		dir = -8
		promoRank = Rank1
		single = (pawns >> 8) &^ all
		double = ((single & RankBB(5)) >> 8) &^ all
	}
	for b := single; b != 0; {
		to := b.Pop()
		if promoRank.Has(to) {
			l.addPromos(to-dir, to, false, noisy)
		} else if !noisy {
			l.add(NewMove(to-dir, to, FlagQuiet))
		}
	}
	if !noisy {
		for b := double; b != 0; {
			to := b.Pop()
			l.add(NewMove(to-2*dir, to, FlagDouble))
		}
	}
	for b := pawns; b != 0; {
		from := b.Pop()
		for a := pawnAtt[us][from] & enemy; a != 0; {
			to := a.Pop()
			if promoRank.Has(to) {
				l.addPromos(from, to, true, noisy)
			} else {
				l.add(NewMove(from, to, FlagCapture))
			}
		}
	}
	if p.ep != NoSquare {
		for b := pawnAtt[them][p.ep] & pawns; b != 0; {
			l.add(NewMove(b.Pop(), p.ep, FlagEP))
		}
	}

	add := func(from Square, att Bitboard) {
		for a := att & targets; a != 0; {
			to := a.Pop()
			if enemy.Has(to) {
				l.add(NewMove(from, to, FlagCapture))
			} else {
				l.add(NewMove(from, to, FlagQuiet))
			}
		}
	}
	for b := p.pieces[us][Knight]; b != 0; {
		s := b.Pop()
		add(s, knightAtt[s])
	}
	for b := p.pieces[us][Bishop]; b != 0; {
		s := b.Pop()
		add(s, BishopAttacks(s, all))
	}
	for b := p.pieces[us][Rook]; b != 0; {
		s := b.Pop()
		add(s, RookAttacks(s, all))
	}
	for b := p.pieces[us][Queen]; b != 0; {
		s := b.Pop()
		add(s, QueenAttacks(s, all))
	}
	k := p.KingSq(us)
	add(k, kingAtt[k])

	if noisy {
		return
	}
	var ks, qs uint8 = CastleWK, CastleWQ
	if us == Black {
		ks, qs = CastleBK, CastleBQ
	}
	if p.castle&(ks|qs) == 0 || p.Attacked(k, them) {
		return
	}
	if p.castle&ks != 0 && all&(SquareBB(k+1)|SquareBB(k+2)) == 0 &&
		!p.Attacked(k+1, them) && !p.Attacked(k+2, them) {
		l.add(NewMove(k, k+2, FlagKingCastle))
	}
	if p.castle&qs != 0 && all&(SquareBB(k-1)|SquareBB(k-2)|SquareBB(k-3)) == 0 &&
		!p.Attacked(k-1, them) && !p.Attacked(k-2, them) {
		l.add(NewMove(k, k-2, FlagQueenCastle))
	}
}

func (p *Position) LegalMoves() []Move {
	var l MoveList
	p.GenMoves(&l, false)
	out := make([]Move, 0, l.N)
	for _, m := range l.Moves[:l.N] {
		if p.MakeLegal(m) {
			p.Unmake()
			out = append(out, m)
		}
	}
	return out
}

func (p *Position) HasLegalMove() bool {
	var l MoveList
	p.GenMoves(&l, false)
	for _, m := range l.Moves[:l.N] {
		if p.MakeLegal(m) {
			p.Unmake()
			return true
		}
	}
	return false
}

// Perft conta as folhas da árvore de lances legais até a profundidade d.
func (p *Position) Perft(d int) uint64 {
	if d == 0 {
		return 1
	}
	var l MoveList
	p.GenMoves(&l, false)
	var n uint64
	for _, m := range l.Moves[:l.N] {
		if p.MakeLegal(m) {
			n += p.Perft(d - 1)
			p.Unmake()
		}
	}
	return n
}
