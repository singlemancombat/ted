package buffer

// Position uses byte offsets (UTF-8). We'll expose helpers for (line,col) later.
type Position = int

type Document interface {
	// Read returns a slice [pos, pos+n) as a string. Panics if out of bounds.
	Read(pos Position, n int) string

	// Insert inserts s at pos. Returns new cursor position after insert.
	Insert(pos Position, s string) Position

	// Delete removes n bytes starting at pos. Returns new cursor position (pos).
	Delete(pos Position, n int) Position

	// Len returns total bytes in the document.
	Len() int

	// SnapshotID returns a monotonically increasing edit sequence number (for invalidation).
	SnapshotID() uint64
}
