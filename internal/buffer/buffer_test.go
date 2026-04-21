package buffer

import (
	"path/filepath"
	"testing"

	"github.com/adinhelfand/minidb/internal/pager"
)

func openTestPool(t *testing.T, cap int) (*BufferPool, *pager.Pager) {
	t.Helper()
	p, err := pager.Open(filepath.Join(t.TempDir(), "buf.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.Close() })
	return New(p, cap), p
}

func TestFetchAndUnpin(t *testing.T) {
	bp, p := openTestPool(t, 4)
	id, _ := p.Allocate()

	pg, err := bp.FetchPage(id)
	if err != nil {
		t.Fatal(err)
	}
	pg[0] = 99
	bp.UnpinPage(id, true)

	if err := bp.FlushAll(); err != nil {
		t.Fatal(err)
	}
	got, _ := p.ReadPage(id)
	if got[0] != 99 {
		t.Fatalf("expected 99, got %d", got[0])
	}
}

func TestEviction(t *testing.T) {
	bp, p := openTestPool(t, 2)
	id0, _ := p.Allocate()
	id1, _ := p.Allocate()
	id2, _ := p.Allocate()

	bp.FetchPage(id0)
	bp.UnpinPage(id0, false)
	bp.FetchPage(id1)
	bp.UnpinPage(id1, false)

	_, err := bp.FetchPage(id2)
	if err != nil {
		t.Fatal(err)
	}
	bp.UnpinPage(id2, false)
}
