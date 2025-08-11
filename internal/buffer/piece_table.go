package buffer

type pieceKind uint8

const (
	pieceOriginal pieceKind = iota
	pieceAdd
)

type piece struct {
	kind pieceKind
	start int
	length int
}

// PieceTable implements Document.
type PieceTable struct {
	orig []byte
	add []byte
	pieces []piece

	seq uint64
}

// NewPieceTableFromBytes creates a doc from initial bytes.
func NewPieceTableFromBytes(b []byte) *PieceTable {
	pt := &PieceTable{
		orig:   make([]byte, len(b)),
		add:    make([]byte, 0, 1024),
		pieces: make([]piece, 0, 16),
		seq:    0,
	}
	copy(pt.orig, b)
	if len(b) > 0 {
		pt.pieces = append(pt.pieces, piece{kind: pieceOriginal, start: 0, length: len(b)})
	}
	return pt
}

// NewPieceTableEmpty creates an empty document.
func NewPieceTableEmpty() *PieceTable {
	return &PieceTable{
		orig:   nil,
		add:    make([]byte, 0, 1024),
		pieces: []piece{},
		seq:    0,
	}
}

func (pt *PieceTable) Len() int {
	sum := 0
	for _, p := range pt.pieces {
		sum += p.length
	}
	return sum
}

// ---- Document interface (stubs for Day 1) ----
func (pt *PieceTable) Read(pos Position, n int) string {
	if n == 0 {
		return ""
	}
	if pos < 0 || n < 0 || pos+n > pt.Len() {
		panic("Read: out of bounds")
	}
	buf := make([]byte, 0, n)
	remain := n
	cur := 0
	for _, pc := range pt.pieces {
		segLen := pc.length
		if pos >= cur+segLen {
			cur += segLen
			continue
		}
		// overlap begines
		segStart := pos - cur
		if segStart < 0 {
			segStart = 0
		}
		take := segLen - segStart
		if take > remain {
			take = remain
		}
		switch pc.kind {
		case pieceOriginal:
			buf = append(buf, pt.orig[pc.start+segStart:pc.start+segStart+take]...)
		case pieceAdd:
			buf = append(buf, pt.add[pc.start+segStart:pc.start+segStart+take]...)
		}
		remain -= take
		cur += take
		pos += take
		if remain == 0 {
			break
		}
	}
	return string(buf)
}

func (pt *PieceTable) Insert(pos Position, s string) Position {
	// Day 1: stub—no actual mutation (to be implemented Day 3).
	// For now, append to end only if pos==Len.
	if pos != pt.Len() {
		panic("Insert: stub only supports append at end on Day 1")
	}
	start := len(pt.add)
	pt.add = append(pt.add, []byte(s)...)
	if len(s) > 0 {
		pt.pieces = append(pt.pieces, piece{kind: pieceAdd, start: start, length: len(s)})
		pt.seq++
	}
	return pt.Len()
}

func (pt *PieceTable) Delete(pos Position, n int) Position {
	// Day 1: stub—no-op delete just to keep CLI compiling.
	if n == 0 {
		return pos
	}
	panic("Delete: not implemented (Day 2/3)")
}

func (pt *PieceTable) SnapshotID() uint64 {
	return pt.seq
}