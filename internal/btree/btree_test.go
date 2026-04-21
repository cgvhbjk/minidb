package btree

import (
	"fmt"
	"testing"
)

func TestBTreeInsertSearch(t *testing.T) {
	bt := New()

	keys := []string{"banana", "apple", "cherry", "date", "elderberry"}
	for _, k := range keys {
		bt.Insert([]byte(k), []byte("val:"+k))
	}

	for _, k := range keys {
		val, ok := bt.Search([]byte(k))
		if !ok {
			t.Errorf("key %q not found", k)
			continue
		}
		want := "val:" + k
		if string(val) != want {
			t.Errorf("key %q: want %q, got %q", k, want, val)
		}
	}

	if _, ok := bt.Search([]byte("missing")); ok {
		t.Error("expected miss for 'missing'")
	}
}

func TestBTreeManyInserts(t *testing.T) {
	bt := New()
	n := 1000
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("key-%05d", i)
		bt.Insert([]byte(key), []byte(key))
	}
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("key-%05d", i)
		if _, ok := bt.Search([]byte(key)); !ok {
			t.Fatalf("key %q missing after %d inserts", key, n)
		}
	}
}
