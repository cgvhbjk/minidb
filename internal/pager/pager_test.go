package pager

import (
	"path/filepath"
	"testing"
)

func TestPagerReadWrite(t *testing.T) {
	p, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	id, err := p.Allocate()
	if err != nil {
		t.Fatal(err)
	}

	var pg Page
	pg[0] = 0xDE
	pg[1] = 0xAD
	if err := p.WritePage(id, &pg); err != nil {
		t.Fatal(err)
	}

	got, err := p.ReadPage(id)
	if err != nil {
		t.Fatal(err)
	}
	if got[0] != 0xDE || got[1] != 0xAD {
		t.Fatalf("expected [0xDE 0xAD], got [%#x %#x]", got[0], got[1])
	}
}

func TestPagerPersistence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "persist.db")

	p, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := p.Allocate()
	var pg Page
	pg[100] = 42
	p.WritePage(id, &pg)
	p.Close()

	p2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer p2.Close()

	got, err := p2.ReadPage(id)
	if err != nil {
		t.Fatal(err)
	}
	if got[100] != 42 {
		t.Fatalf("expected 42, got %d", got[100])
	}
}
