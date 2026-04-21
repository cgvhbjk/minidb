package sql

import "testing"

func TestParseSelect(t *testing.T) {
	stmt, err := NewParser("SELECT name FROM users WHERE age > 30").Parse()
	if err != nil {
		t.Fatal(err)
	}
	sel, ok := stmt.(*SelectStmt)
	if !ok {
		t.Fatalf("want *SelectStmt, got %T", stmt)
	}
	if sel.Table != "users" {
		t.Errorf("want table 'users', got %q", sel.Table)
	}
	if len(sel.Columns) != 1 || sel.Columns[0] != "name" {
		t.Errorf("want columns [name], got %v", sel.Columns)
	}
	if sel.Where == nil {
		t.Error("expected WHERE clause")
	}
}

func TestParseSelectStar(t *testing.T) {
	stmt, err := NewParser("SELECT * FROM products").Parse()
	if err != nil {
		t.Fatal(err)
	}
	sel := stmt.(*SelectStmt)
	if len(sel.Columns) != 1 || sel.Columns[0] != "*" {
		t.Errorf("want [*], got %v", sel.Columns)
	}
}

func TestParseCreateTable(t *testing.T) {
	stmt, err := NewParser("CREATE TABLE users (id INTEGER, name TEXT)").Parse()
	if err != nil {
		t.Fatal(err)
	}
	ct := stmt.(*CreateTableStmt)
	if ct.Table != "users" {
		t.Errorf("want table 'users', got %q", ct.Table)
	}
	if len(ct.Columns) != 2 {
		t.Errorf("want 2 columns, got %d", len(ct.Columns))
	}
}

func TestParseInsert(t *testing.T) {
	stmt, err := NewParser("INSERT INTO users VALUES (1, 'alice')").Parse()
	if err != nil {
		t.Fatal(err)
	}
	ins := stmt.(*InsertStmt)
	if ins.Table != "users" {
		t.Errorf("want table 'users', got %q", ins.Table)
	}
	if len(ins.Values) != 2 {
		t.Errorf("want 2 values, got %d", len(ins.Values))
	}
}
