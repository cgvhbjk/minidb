package executor

import "testing"

type staticScan struct {
	rows []Row
	pos  int
}

func (s *staticScan) Open() error  { s.pos = 0; return nil }
func (s *staticScan) Close() error { return nil }
func (s *staticScan) Next() (Row, error) {
	if s.pos >= len(s.rows) {
		return nil, nil
	}
	row := s.rows[s.pos]
	s.pos++
	return row, nil
}

func TestCollect(t *testing.T) {
	scan := &staticScan{
		rows: []Row{
			{1, "alice"},
			{2, "bob"},
		},
	}
	res, err := Collect(scan)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 2 {
		t.Fatalf("want 2 rows, got %d", len(res.Rows))
	}
	if res.Rows[0][1] != "alice" {
		t.Errorf("want 'alice', got %v", res.Rows[0][1])
	}
}
