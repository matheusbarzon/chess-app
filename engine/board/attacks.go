package board

import "math/bits"

var (
	knightAtt [64]Bitboard
	kingAtt   [64]Bitboard
	pawnAtt   [2][64]Bitboard
)

type magicEntry struct {
	mask  Bitboard
	magic uint64
	shift uint
	table []Bitboard
}

var rookM, bishopM [64]magicEntry

var (
	rookDirs   = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	bishopDirs = [4][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
)

func on(f, r int) bool { return f >= 0 && f < 8 && r >= 0 && r < 8 }

func init() {
	knightD := [8][2]int{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}}
	kingD := [8][2]int{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}
	for s := 0; s < 64; s++ {
		f, r := s&7, s>>3
		for _, d := range knightD {
			if on(f+d[0], r+d[1]) {
				knightAtt[s] |= SquareBB(Sq(f+d[0], r+d[1]))
			}
		}
		for _, d := range kingD {
			if on(f+d[0], r+d[1]) {
				kingAtt[s] |= SquareBB(Sq(f+d[0], r+d[1]))
			}
		}
		for _, df := range []int{-1, 1} {
			if on(f+df, r+1) {
				pawnAtt[White][s] |= SquareBB(Sq(f+df, r+1))
			}
			if on(f+df, r-1) {
				pawnAtt[Black][s] |= SquareBB(Sq(f+df, r-1))
			}
		}
	}
	seed := uint64(0x9E3779B97F4A7C15)
	findMagics(&rookM, rookDirs, &seed)
	findMagics(&bishopM, bishopDirs, &seed)
	initZobrist()
}

func slide(s int, occ Bitboard, dirs [4][2]int) Bitboard {
	var a Bitboard
	f0, r0 := s&7, s>>3
	for _, d := range dirs {
		for f, r := f0+d[0], r0+d[1]; on(f, r); f, r = f+d[0], r+d[1] {
			b := SquareBB(Sq(f, r))
			a |= b
			if occ&b != 0 {
				break
			}
		}
	}
	return a
}

// Casas que influenciam o ataque: o raio sem a última casa (a borda).
func relevantMask(s int, dirs [4][2]int) Bitboard {
	var a Bitboard
	f0, r0 := s&7, s>>3
	for _, d := range dirs {
		for f, r := f0+d[0], r0+d[1]; on(f+d[0], r+d[1]); f, r = f+d[0], r+d[1] {
			a |= SquareBB(Sq(f, r))
		}
	}
	return a
}

func splitmix(s *uint64) uint64 {
	*s += 0x9E3779B97F4A7C15
	z := *s
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// Procura os números mágicos com semente fixa: o resultado é sempre o mesmo.
func findMagics(m *[64]magicEntry, dirs [4][2]int, rng *uint64) {
	for s := 0; s < 64; s++ {
		mask := relevantMask(s, dirs)
		n := mask.Count()
		size := 1 << n
		occs := make([]Bitboard, 0, size)
		atts := make([]Bitboard, 0, size)
		for sub := Bitboard(0); ; {
			occs = append(occs, sub)
			atts = append(atts, slide(s, sub, dirs))
			sub = (sub - mask) & mask
			if sub == 0 {
				break
			}
		}
		table := make([]Bitboard, size)
		epoch := make([]int, size)
		shift := uint(64 - n)
		for attempt := 1; ; attempt++ {
			mg := splitmix(rng) & splitmix(rng) & splitmix(rng)
			if bits.OnesCount64((uint64(mask)*mg)>>56) < 6 {
				continue
			}
			ok := true
			for i := range occs {
				idx := (uint64(occs[i]) * mg) >> shift
				if epoch[idx] != attempt {
					epoch[idx] = attempt
					table[idx] = atts[i]
				} else if table[idx] != atts[i] {
					ok = false
					break
				}
			}
			if ok {
				m[s] = magicEntry{mask, mg, shift, table}
				break
			}
		}
	}
}

func KnightAttacks(s Square) Bitboard        { return knightAtt[s] }
func KingAttacks(s Square) Bitboard          { return kingAtt[s] }
func PawnAttacks(c Color, s Square) Bitboard { return pawnAtt[c][s] }

func RookAttacks(s Square, occ Bitboard) Bitboard {
	e := &rookM[s]
	return e.table[(uint64(occ&e.mask)*e.magic)>>e.shift]
}

func BishopAttacks(s Square, occ Bitboard) Bitboard {
	e := &bishopM[s]
	return e.table[(uint64(occ&e.mask)*e.magic)>>e.shift]
}

func QueenAttacks(s Square, occ Bitboard) Bitboard {
	return RookAttacks(s, occ) | BishopAttacks(s, occ)
}
