package sql

import "testing"

func TestLexerSelect(t *testing.T) {
	l := NewLexer("SELECT name, age FROM users WHERE age > 30")
	tokens := l.Tokenize()

	want := []TokenType{SELECT, IDENT, COMMA, IDENT, FROM, IDENT, WHERE, IDENT, GT, NUMBER, EOF}
	if len(tokens) != len(want) {
		t.Fatalf("want %d tokens, got %d: %v", len(want), len(tokens), tokens)
	}
	for i, tt := range want {
		if tokens[i].Type != tt {
			t.Errorf("token[%d]: want %v, got %v (%q)", i, tt, tokens[i].Type, tokens[i].Literal)
		}
	}
}

func TestLexerCreateTable(t *testing.T) {
	tokens := NewLexer("CREATE TABLE users (id INTEGER, name TEXT)").Tokenize()
	if tokens[0].Type != CREATE {
		t.Errorf("want CREATE, got %v", tokens[0].Type)
	}
	if tokens[1].Type != TABLE {
		t.Errorf("want TABLE, got %v", tokens[1].Type)
	}
}

func TestLexerString(t *testing.T) {
	tokens := NewLexer("'hello world'").Tokenize()
	if tokens[0].Type != STRING || tokens[0].Literal != "hello world" {
		t.Errorf("want STRING 'hello world', got %v %q", tokens[0].Type, tokens[0].Literal)
	}
}
