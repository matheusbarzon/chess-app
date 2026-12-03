package board

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const StartFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

func ParseFEN(fen string) (*Position, error) {
	f := strings.Fields(fen)
	if len(f) < 4 {
		return nil, errors.New("FEN incompleta")
	}
	p := &Position{ep: NoSquare, fullmove: 1}
	rank, file := 7, 0
	for _, ch := range f[0] {
		switch {
		case ch == '/':
			if file != 8 {
				return nil, errors.New("FEN: fileira com tamanho errado")
			}
			rank, file = rank-1, 0
		case ch >= '1' && ch <= '8':
			file += int(ch - '0')
		default:
			i := strings.IndexRune(pieceChars, ch)
			if i < 0 || file > 7 || rank < 0 {
				return nil, fmt.Errorf("FEN: caractere inválido %q", ch)
			}
			p.put(Sq(file, rank), Piece(i+1))
			file++
		}
	}
	if rank != 0 || file != 8 {
		return nil, errors.New("FEN: tabuleiro incompleto")
	}
	if p.pieces[White][King].Count() != 1 || p.pieces[Black][King].Count() != 1 {
		return nil, errors.New("FEN: cada lado precisa de um rei")
	}
	switch f[1] {
	case "w":
		p.side = White
	case "b":
		p.side = Black
		p.hash ^= zSide
	default:
		return nil, errors.New("FEN: lado inválido")
	}
	if f[2] != "-" {
		for _, ch := range f[2] {
			switch ch {
			case 'K':
				p.castle |= CastleWK
			case 'Q':
				p.castle |= CastleWQ
			case 'k':
				p.castle |= CastleBK
			case 'q':
				p.castle |= CastleBQ
			default:
				return nil, errors.New("FEN: roque inválido")
			}
		}
	}
	// Descarta direitos de roque sem rei ou torre na casa inicial.
	need := []struct {
		flag uint8
		king Square
		rook Square
		c    Color
	}{{CastleWK, 4, 7, White}, {CastleWQ, 4, 0, White}, {CastleBK, 60, 63, Black}, {CastleBQ, 60, 56, Black}}
	for _, n := range need {
		if p.board[n.king] != MakePiece(n.c, King) || p.board[n.rook] != MakePiece(n.c, Rook) {
			p.castle &^= n.flag
		}
	}
	p.hash ^= zCastle[p.castle]
	if f[3] != "-" {
		s, ok := ParseSquare(f[3])
		if !ok {
			return nil, errors.New("FEN: en passant inválido")
		}
		if pawnAtt[p.side^1][s]&p.pieces[p.side][Pawn] != 0 {
			p.ep = s
			p.hash ^= zEP[s.File()]
		}
	}
	if len(f) >= 6 {
		p.halfmove, _ = strconv.Atoi(f[4])
		if n, err := strconv.Atoi(f[5]); err == nil && n > 0 {
			p.fullmove = n
		}
	}
	if p.Attacked(p.KingSq(p.side^1), p.side) {
		return nil, errors.New("FEN: o lado que não joga está em xeque")
	}
	p.hashes = []uint64{p.hash}
	return p, nil
}

func (p *Position) FEN() string {
	var b strings.Builder
	for r := 7; r >= 0; r-- {
		empty := 0
		for f := 0; f < 8; f++ {
			pc := p.board[Sq(f, r)]
			if pc == Empty {
				empty++
				continue
			}
			if empty > 0 {
				b.WriteByte(byte('0' + empty))
				empty = 0
			}
			b.WriteString(pc.String())
		}
		if empty > 0 {
			b.WriteByte(byte('0' + empty))
		}
		if r > 0 {
			b.WriteByte('/')
		}
	}
	if p.side == White {
		b.WriteString(" w ")
	} else {
		b.WriteString(" b ")
	}
	c := ""
	for i, ch := range "KQkq" {
		if p.castle&(1<<i) != 0 {
			c += string(ch)
		}
	}
	if c == "" {
		c = "-"
	}
	b.WriteString(c + " " + p.ep.String())
	fmt.Fprintf(&b, " %d %d", p.halfmove, p.fullmove)
	return b.String()
}

// ParseUCI acha o lance legal com essa notação ("e2e4", "e7e8q").
func (p *Position) ParseUCI(s string) (Move, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, m := range p.LegalMoves() {
		if m.UCI() == s {
			return m, nil
		}
	}
	return NullMove, fmt.Errorf("lance ilegal: %s", s)
}

const sanLetters = "PNBRQK"

// SAN em inglês (Nf3, exd5, O-O, e8=Q+). A tela traduz as letras.
func (p *Position) SAN(m Move) string {
	var s string
	from, to := m.From(), m.To()
	pt := p.board[from].Type()
	switch {
	case m.Flag() == FlagKingCastle:
		s = "O-O"
	case m.Flag() == FlagQueenCastle:
		s = "O-O-O"
	case pt == Pawn:
		if m.IsCapture() {
			s = string(rune('a'+from.File())) + "x"
		}
		s += to.String()
		if m.IsPromo() {
			s += "=" + string(sanLetters[m.Promo()])
		}
	default:
		s = string(sanLetters[pt])
		sameFile, sameRank, other := false, false, false
		for _, o := range p.LegalMoves() {
			if o.To() == to && o.From() != from && p.board[o.From()].Type() == pt {
				other = true
				sameFile = sameFile || o.From().File() == from.File()
				sameRank = sameRank || o.From().Rank() == from.Rank()
			}
		}
		if other {
			switch {
			case !sameFile:
				s += string(rune('a' + from.File()))
			case !sameRank:
				s += string(rune('1' + from.Rank()))
			default:
				s += from.String()
			}
		}
		if m.IsCapture() {
			s += "x"
		}
		s += to.String()
	}
	p.Make(m)
	if p.InCheck() {
		if p.HasLegalMove() {
			s += "+"
		} else {
			s += "#"
		}
	}
	p.Unmake()
	return s
}

// ParseSAN aceita SAN com ou sem x, =, +, # e anotações (!?).
func (p *Position) ParseSAN(san string) (Move, error) {
	s := strings.TrimRight(strings.TrimSpace(san), "+#!?")
	s = strings.ReplaceAll(s, "0", "O")
	legal := p.LegalMoves()
	if s == "O-O" || s == "O-O-O" {
		flag := FlagKingCastle
		if s == "O-O-O" {
			flag = FlagQueenCastle
		}
		for _, m := range legal {
			if m.Flag() == flag {
				return m, nil
			}
		}
		return NullMove, fmt.Errorf("roque ilegal: %s", san)
	}
	s = strings.NewReplacer("x", "", "=", "", "-", "", ":", "").Replace(s)
	pt := Pawn
	if s != "" && strings.ContainsRune("NBRQK", rune(s[0])) {
		pt = PieceType(strings.IndexByte(sanLetters, s[0]))
		s = s[1:]
	}
	promo := NoType
	if pt == Pawn && len(s) > 2 {
		if i := strings.IndexByte("NBRQ", strings.ToUpper(s[len(s)-1:])[0]); i >= 0 {
			promo = Knight + PieceType(i)
			s = s[:len(s)-1]
		}
	}
	if len(s) < 2 {
		return NullMove, fmt.Errorf("lance inválido: %s", san)
	}
	to, ok := ParseSquare(s[len(s)-2:])
	if !ok {
		return NullMove, fmt.Errorf("lance inválido: %s", san)
	}
	dis := s[:len(s)-2]
	var found []Move
	for _, m := range legal {
		if m.To() != to || p.board[m.From()].Type() != pt || m.Promo() != promo {
			continue
		}
		fs := m.From().String()
		match := true
		for _, ch := range dis {
			if !strings.ContainsRune(fs, ch) {
				match = false
			}
		}
		if match {
			found = append(found, m)
		}
	}
	if len(found) != 1 {
		if len(found) == 0 {
			return NullMove, fmt.Errorf("lance ilegal: %s", san)
		}
		return NullMove, fmt.Errorf("lance ambíguo: %s", san)
	}
	return found[0], nil
}
