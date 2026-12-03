package board

// Move em 16 bits: origem (6), destino (6), flag (4).
type Move uint16

const (
	FlagQuiet       = 0
	FlagDouble      = 1
	FlagKingCastle  = 2
	FlagQueenCastle = 3
	FlagCapture     = 4
	FlagEP          = 5
	FlagPromo       = 8  // +0..3 = cavalo, bispo, torre, dama
	FlagPromoCap    = 12 // idem, com captura
)

const NullMove Move = 0

func NewMove(from, to Square, flag int) Move {
	return Move(uint16(from) | uint16(to)<<6 | uint16(flag)<<12)
}

func (m Move) From() Square    { return Square(m & 63) }
func (m Move) To() Square      { return Square((m >> 6) & 63) }
func (m Move) Flag() int       { return int(m >> 12) }
func (m Move) IsCapture() bool { return m.Flag()&4 != 0 }
func (m Move) IsPromo() bool   { return m.Flag()&8 != 0 }
func (m Move) IsCastle() bool  { f := m.Flag(); return f == FlagKingCastle || f == FlagQueenCastle }
func (m Move) Promo() PieceType {
	if !m.IsPromo() {
		return NoType
	}
	return Knight + PieceType(m.Flag()&3)
}

// UCI devolve o lance no formato "e2e4" / "e7e8q".
func (m Move) UCI() string {
	if m == NullMove {
		return "0000"
	}
	s := m.From().String() + m.To().String()
	if m.IsPromo() {
		s += string("nbrq"[m.Flag()&3])
	}
	return s
}

const (
	CastleWK uint8 = 1 << iota
	CastleWQ
	CastleBK
	CastleBQ
)

type undo struct {
	move     Move
	captured Piece
	castle   uint8
	ep       Square
	halfmove int
	hash     uint64
}

type Position struct {
	pieces   [2][6]Bitboard
	occ      [2]Bitboard
	board    [64]Piece
	side     Color
	castle   uint8
	ep       Square
	halfmove int
	fullmove int
	hash     uint64
	stack    []undo
	hashes   []uint64 // um por posição da partida; o último é o atual
}

var (
	zPiece  [13][64]uint64
	zCastle [16]uint64
	zEP     [8]uint64
	zSide   uint64
)

var castleMask [64]uint8

func initZobrist() {
	seed := uint64(0x2545F4914F6CDD1D)
	for p := 1; p < 13; p++ {
		for s := 0; s < 64; s++ {
			zPiece[p][s] = splitmix(&seed)
		}
	}
	for i := range zCastle {
		zCastle[i] = splitmix(&seed)
	}
	for i := range zEP {
		zEP[i] = splitmix(&seed)
	}
	zSide = splitmix(&seed)
	for i := range castleMask {
		castleMask[i] = 15
	}
	castleMask[Sq(4, 0)] &^= CastleWK | CastleWQ
	castleMask[Sq(7, 0)] &^= CastleWK
	castleMask[Sq(0, 0)] &^= CastleWQ
	castleMask[Sq(4, 7)] &^= CastleBK | CastleBQ
	castleMask[Sq(7, 7)] &^= CastleBK
	castleMask[Sq(0, 7)] &^= CastleBQ
}

func (p *Position) Pieces(c Color, t PieceType) Bitboard { return p.pieces[c][t] }
func (p *Position) Occupied(c Color) Bitboard            { return p.occ[c] }
func (p *Position) All() Bitboard                        { return p.occ[0] | p.occ[1] }
func (p *Position) At(s Square) Piece                    { return p.board[s] }
func (p *Position) Side() Color                          { return p.side }
func (p *Position) Hash() uint64                         { return p.hash }
func (p *Position) Halfmove() int                        { return p.halfmove }
func (p *Position) Fullmove() int                        { return p.fullmove }
func (p *Position) KingSq(c Color) Square                { return p.pieces[c][King].LSB() }
func (p *Position) Ply() int                             { return len(p.stack) }

// Clone copia a posição, sem o histórico de lances (os hashes ficam, para a repetição).
func (p *Position) Clone() *Position {
	q := *p
	q.stack = nil
	q.hashes = append([]uint64(nil), p.hashes...)
	return &q
}

func (p *Position) put(s Square, pc Piece) {
	c, t := pc.Color(), pc.Type()
	b := SquareBB(s)
	p.pieces[c][t] |= b
	p.occ[c] |= b
	p.board[s] = pc
	p.hash ^= zPiece[pc][s]
}

func (p *Position) remove(s Square) {
	pc := p.board[s]
	c, t := pc.Color(), pc.Type()
	b := SquareBB(s)
	p.pieces[c][t] &^= b
	p.occ[c] &^= b
	p.board[s] = Empty
	p.hash ^= zPiece[pc][s]
}

func (p *Position) shift(from, to Square) {
	pc := p.board[from]
	p.remove(from)
	p.put(to, pc)
}

// Attacked diz se a casa s é atacada pela cor by.
func (p *Position) Attacked(s Square, by Color) bool {
	occ := p.All()
	pc := &p.pieces[by]
	return pawnAtt[by^1][s]&pc[Pawn] != 0 ||
		knightAtt[s]&pc[Knight] != 0 ||
		kingAtt[s]&pc[King] != 0 ||
		BishopAttacks(s, occ)&(pc[Bishop]|pc[Queen]) != 0 ||
		RookAttacks(s, occ)&(pc[Rook]|pc[Queen]) != 0
}

func (p *Position) InCheck() bool { return p.Attacked(p.KingSq(p.side), p.side^1) }

// Make aplica um lance pseudo-legal.
func (p *Position) Make(m Move) {
	us, them := p.side, p.side^1
	from, to := m.From(), m.To()
	u := undo{move: m, castle: p.castle, ep: p.ep, halfmove: p.halfmove, hash: p.hash}
	if p.ep != NoSquare {
		p.hash ^= zEP[p.ep.File()]
	}
	p.hash ^= zCastle[p.castle]
	p.ep = NoSquare
	p.halfmove++
	flag := m.Flag()
	if flag == FlagEP {
		capSq := to - 8
		if us == Black {
			capSq = to + 8
		}
		u.captured = p.board[capSq]
		p.remove(capSq)
	} else if m.IsCapture() {
		u.captured = p.board[to]
		p.remove(to)
	}
	if u.captured != Empty {
		p.halfmove = 0
	}
	isPawn := p.board[from].Type() == Pawn
	p.shift(from, to)
	if isPawn {
		p.halfmove = 0
		if flag == FlagDouble {
			ep := (from + to) / 2
			// Só marca en passant se um peão adversário puder capturar (vale para a repetição).
			if pawnAtt[us][ep]&p.pieces[them][Pawn] != 0 {
				p.ep = ep
			}
		}
		if m.IsPromo() {
			p.remove(to)
			p.put(to, MakePiece(us, m.Promo()))
		}
	}
	switch flag {
	case FlagKingCastle:
		p.shift(from+3, from+1)
	case FlagQueenCastle:
		p.shift(from-4, from-1)
	}
	p.castle &= castleMask[from] & castleMask[to]
	p.hash ^= zCastle[p.castle]
	if p.ep != NoSquare {
		p.hash ^= zEP[p.ep.File()]
	}
	if us == Black {
		p.fullmove++
	}
	p.side = them
	p.hash ^= zSide
	p.stack = append(p.stack, u)
	p.hashes = append(p.hashes, p.hash)
}

func (p *Position) Unmake() {
	u := p.stack[len(p.stack)-1]
	p.stack = p.stack[:len(p.stack)-1]
	p.hashes = p.hashes[:len(p.hashes)-1]
	m := u.move
	p.side ^= 1
	us := p.side
	from, to := m.From(), m.To()
	if us == Black {
		p.fullmove--
	}
	if m.IsPromo() {
		p.remove(to)
		p.put(to, MakePiece(us, Pawn))
	}
	p.shift(to, from)
	switch m.Flag() {
	case FlagKingCastle:
		p.shift(from+1, from+3)
	case FlagQueenCastle:
		p.shift(from-1, from-4)
	}
	if u.captured != Empty {
		capSq := to
		if m.Flag() == FlagEP {
			if us == White {
				capSq = to - 8
			} else {
				capSq = to + 8
			}
		}
		p.put(capSq, u.captured)
	}
	p.castle, p.ep, p.halfmove, p.hash = u.castle, u.ep, u.halfmove, u.hash
}

// MakeLegal aplica o lance se ele não deixar o próprio rei em xeque.
func (p *Position) MakeLegal(m Move) bool {
	p.Make(m)
	if p.Attacked(p.KingSq(p.side^1), p.side) {
		p.Unmake()
		return false
	}
	return true
}

func (p *Position) MakeNull() {
	p.stack = append(p.stack, undo{move: NullMove, castle: p.castle, ep: p.ep, halfmove: p.halfmove, hash: p.hash})
	if p.ep != NoSquare {
		p.hash ^= zEP[p.ep.File()]
	}
	p.ep = NoSquare
	p.side ^= 1
	p.hash ^= zSide
	p.halfmove = 0 // corta a busca de repetição antes do lance nulo
	p.hashes = append(p.hashes, p.hash)
}

func (p *Position) UnmakeNull() {
	u := p.stack[len(p.stack)-1]
	p.stack = p.stack[:len(p.stack)-1]
	p.hashes = p.hashes[:len(p.hashes)-1]
	p.side ^= 1
	p.ep, p.halfmove, p.hash = u.ep, u.halfmove, u.hash
}

// IsRepetition: a posição atual já apareceu antes (desde o último lance irreversível).
func (p *Position) IsRepetition() bool {
	n := len(p.hashes)
	for i := n - 3; i >= 0 && i >= n-1-p.halfmove; i -= 2 {
		if p.hashes[i] == p.hash {
			return true
		}
	}
	return false
}

// RepetitionCount conta quantas vezes a posição atual ocorreu, incluindo agora.
func (p *Position) RepetitionCount() int {
	n, c := len(p.hashes), 1
	for i := n - 3; i >= 0 && i >= n-1-p.halfmove; i -= 2 {
		if p.hashes[i] == p.hash {
			c++
		}
	}
	return c
}

func (p *Position) InsufficientMaterial() bool {
	for c := White; c <= Black; c++ {
		if p.pieces[c][Pawn]|p.pieces[c][Rook]|p.pieces[c][Queen] != 0 {
			return false
		}
	}
	minors := 0
	for c := White; c <= Black; c++ {
		minors += (p.pieces[c][Knight] | p.pieces[c][Bishop]).Count()
	}
	if minors <= 1 {
		return true
	}
	if p.pieces[0][Knight]|p.pieces[1][Knight] != 0 {
		return false
	}
	const dark Bitboard = 0xAA55AA55AA55AA55
	b := p.pieces[0][Bishop] | p.pieces[1][Bishop]
	return b&dark == 0 || b&^dark == 0
}

type Outcome struct {
	Over   bool
	Draw   bool
	Winner Color
	Reason string // checkmate | stalemate | fifty | repetition | material
}

func (p *Position) Outcome() Outcome {
	if !p.HasLegalMove() {
		if p.InCheck() {
			return Outcome{Over: true, Winner: p.side ^ 1, Reason: "checkmate"}
		}
		return Outcome{Over: true, Draw: true, Reason: "stalemate"}
	}
	switch {
	case p.halfmove >= 100:
		return Outcome{Over: true, Draw: true, Reason: "fifty"}
	case p.RepetitionCount() >= 3:
		return Outcome{Over: true, Draw: true, Reason: "repetition"}
	case p.InsufficientMaterial():
		return Outcome{Over: true, Draw: true, Reason: "material"}
	}
	return Outcome{}
}
