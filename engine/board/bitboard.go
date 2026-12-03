// Package board implementa as regras do xadrez com bitboards.
package board

import "math/bits"

type Bitboard uint64

const (
	FileA Bitboard = 0x0101010101010101
	FileH Bitboard = FileA << 7
	Rank1 Bitboard = 0xFF
	Rank2 Bitboard = Rank1 << 8
	Rank7 Bitboard = Rank1 << 48
	Rank8 Bitboard = Rank1 << 56
)

func (b Bitboard) Count() int        { return bits.OnesCount64(uint64(b)) }
func (b Bitboard) LSB() Square       { return Square(bits.TrailingZeros64(uint64(b))) }
func (b Bitboard) Has(s Square) bool { return b&SquareBB(s) != 0 }

// Pop remove e devolve a casa menos significativa.
func (b *Bitboard) Pop() Square {
	s := b.LSB()
	*b &= *b - 1
	return s
}

func SquareBB(s Square) Bitboard { return 1 << uint(s) }
func FileBB(f int) Bitboard      { return FileA << uint(f) }
func RankBB(r int) Bitboard      { return Rank1 << (8 * uint(r)) }

// Square vai de 0 (a1) a 63 (h8).
type Square int8

const NoSquare Square = -1

func Sq(file, rank int) Square { return Square(rank*8 + file) }
func (s Square) File() int     { return int(s) & 7 }
func (s Square) Rank() int     { return int(s) >> 3 }

func (s Square) String() string {
	if s < 0 || s > 63 {
		return "-"
	}
	return string([]byte{'a' + byte(s.File()), '1' + byte(s.Rank())})
}

func ParseSquare(str string) (Square, bool) {
	if len(str) != 2 || str[0] < 'a' || str[0] > 'h' || str[1] < '1' || str[1] > '8' {
		return NoSquare, false
	}
	return Sq(int(str[0]-'a'), int(str[1]-'1')), true
}

type Color uint8

const (
	White Color = iota
	Black
)

func (c Color) Other() Color { return c ^ 1 }

type PieceType uint8

const (
	Pawn PieceType = iota
	Knight
	Bishop
	Rook
	Queen
	King
	NoType
)

// Piece: 0 = vazio; senão 1 + cor*6 + tipo.
type Piece uint8

const Empty Piece = 0

func MakePiece(c Color, t PieceType) Piece { return Piece(1 + uint8(c)*6 + uint8(t)) }
func (p Piece) Color() Color               { return Color((p - 1) / 6) }
func (p Piece) Type() PieceType {
	if p == Empty {
		return NoType
	}
	return PieceType((p - 1) % 6)
}

const pieceChars = "PNBRQKpnbrqk"

// String devolve a letra FEN ("P", "n"...) ou "" para vazio.
func (p Piece) String() string {
	if p == Empty {
		return ""
	}
	return string(pieceChars[p-1])
}
