package wal

import (
	"path/filepath"
	"testing"
)

func TestWALAppendReadAll(t *testing.T) {
	w, err := Open(filepath.Join(t.TempDir(), "test.wal"))
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	records := []Record{
		{Type: RecordWrite, TxID: 1, PageID: 0, Data: []byte("page0data")},
		{Type: RecordWrite, TxID: 1, PageID: 1, Data: []byte("page1data")},
		{Type: RecordCommit, TxID: 1},
	}
	for _, r := range records {
		if err := w.Append(r); err != nil {
			t.Fatal(err)
		}
	}

	got, err := w.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(records) {
		t.Fatalf("want %d records, got %d", len(records), len(got))
	}
	for i, r := range got {
		if r.Type != records[i].Type || r.TxID != records[i].TxID {
			t.Errorf("record %d: want %+v, got %+v", i, records[i], r)
		}
	}
}
