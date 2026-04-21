package storage

import (
	"bytes"
	"testing"

	"github.com/adinhelfand/minidb/internal/pager"
)

func TestSlottedPageInsertGet(t *testing.T) {
	var raw pager.Page
	sp := WrapPage(&raw)

	rows := [][]byte{
		[]byte("hello"),
		[]byte("world"),
		[]byte("minidb"),
	}

	ids := make([]SlotID, len(rows))
	for i, row := range rows {
		id, err := sp.Insert(row)
		if err != nil {
			t.Fatalf("insert[%d]: %v", i, err)
		}
		ids[i] = id
	}

	for i, id := range ids {
		got, err := sp.Get(id)
		if err != nil {
			t.Fatalf("get[%d]: %v", i, err)
		}
		if !bytes.Equal(got, rows[i]) {
			t.Fatalf("slot %d: want %q, got %q", id, rows[i], got)
		}
	}
}

func TestSlottedPageFull(t *testing.T) {
	var raw pager.Page
	sp := WrapPage(&raw)

	payload := make([]byte, 512)
	for {
		_, err := sp.Insert(payload)
		if err == ErrPageFull {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}
