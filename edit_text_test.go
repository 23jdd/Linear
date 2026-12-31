package ui

import "testing"

func TestEditUTF16Offsets(t *testing.T) {
	text := "A中🙂Z"
	for _, x := range []struct{ bytes, units int }{{0, 0}, {1, 1}, {4, 2}, {8, 4}, {9, 5}} {
		if got := editUTF16Offset(text, x.bytes); got != x.units {
			t.Fatalf("byte %d -> %d, want %d", x.bytes, got, x.units)
		}
		if got := editByteOffset(text, x.units, false); got != x.bytes {
			t.Fatalf("unit %d -> %d, want %d", x.units, got, x.bytes)
		}
	}
	if editByteOffset(text, 3, false) != 4 || editByteOffset(text, 3, true) != 8 {
		t.Fatal("split surrogate must snap to a rune boundary")
	}
	defer func() {
		if recover() == nil {
			t.Error("expected invalid byte offset to panic")
		}
	}()
	editUTF16Offset(text, 5)
}

func TestEditDiff(t *testing.T) {
	for _, x := range []struct {
		old, next  string
		start, end int
		kind       string
		a, b       int
		inserted   string
	}{
		{"aaa", "aa", 2, 2, "deleteContentBackward", 1, 2, ""},
		{"A🙂B", "A中B", 1, 5, "insertText", 1, 5, "中"},
		{"你", "你好", 3, 3, "insertCompositionText", 3, 3, "好"},
		{"A🙂B", "AB", 5, 5, "deleteContentBackward", 1, 5, ""},
		{"A🙂B", "AB", 1, 1, "deleteContentForward", 1, 5, ""},
		{"abc", "abc", 1, 2, "insertText", 1, 2, "b"},
	} {
		a, b, s := diffEdit(x.old, x.next, x.start, x.end, x.kind)
		if a != x.a || b != x.b || s != x.inserted || x.old[:a]+s+x.old[b:] != x.next {
			t.Fatalf("diff %q -> %q = %d,%d,%q", x.old, x.next, a, b, s)
		}
	}
}
