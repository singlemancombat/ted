package buffer

import "testing"

func TestEmptyDoc(t *testing.T) {
	doc := NewPieceTableEmpty()
	if doc.Len() != 0 {
		t.Fatalf("expected len 0")
	}
}

func TestAppendOnlyInsertDay1(t *testing.T) {
	doc := NewPieceTableFromBytes([]byte("abc"))
	// append only 
	doc.Insert(doc.Len(), "xyz")
	got := doc.Read(0, doc.Len())
	if got != "abcxyz" {
		t.Fatalf("expected abcxyz, got %q", got)
	}
}