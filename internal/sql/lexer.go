package sql

import (
	"strings"
	"unicode"
)

type TokenType int

const (
	EOF TokenType = iota
	ILLEGAL

	IDENT
	NUMBER
	STRING

	SELECT
	FROM
	WHERE
	INSERT
	INTO
	VALUES
	CREATE
	TABLE

	COMMA
	LPAREN
	RPAREN
	SEMICOLON
	ASTERISK

	EQ
	NEQ
	LT
	GT
	LTE
	GTE
)

var keywords = map[string]TokenType{
	"SELECT": SELECT,
	"FROM":   FROM,
	"WHERE":  WHERE,
	"INSERT": INSERT,
	"INTO":   INTO,
	"VALUES": VALUES,
	"CREATE": CREATE,
	"TABLE":  TABLE,
}

type Token struct {
	Type    TokenType
	Literal string
}

type Lexer struct {
	input string
	pos   int
}

func NewLexer(input string) *Lexer {
	return &Lexer{input: input}
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()
	if l.pos >= len(l.input) {
		return Token{Type: EOF}
	}

	ch := l.input[l.pos]
	switch {
	case ch == '\'':
		return l.readString()
	case unicode.IsLetter(rune(ch)) || ch == '_':
		return l.readIdentOrKeyword()
	case unicode.IsDigit(rune(ch)):
		return l.readNumber()
	}

	l.pos++
	switch ch {
	case ',':
		return Token{Type: COMMA, Literal: ","}
	case '(':
		return Token{Type: LPAREN, Literal: "("}
	case ')':
		return Token{Type: RPAREN, Literal: ")"}
	case ';':
		return Token{Type: SEMICOLON, Literal: ";"}
	case '*':
		return Token{Type: ASTERISK, Literal: "*"}
	case '=':
		return Token{Type: EQ, Literal: "="}
	case '<':
		if l.pos < len(l.input) && l.input[l.pos] == '=' {
			l.pos++
			return Token{Type: LTE, Literal: "<="}
		}
		return Token{Type: LT, Literal: "<"}
	case '>':
		if l.pos < len(l.input) && l.input[l.pos] == '=' {
			l.pos++
			return Token{Type: GTE, Literal: ">="}
		}
		return Token{Type: GT, Literal: ">"}
	case '!':
		if l.pos < len(l.input) && l.input[l.pos] == '=' {
			l.pos++
			return Token{Type: NEQ, Literal: "!="}
		}
	}
	return Token{Type: ILLEGAL, Literal: string(ch)}
}

func (l *Lexer) Tokenize() []Token {
	var tokens []Token
	for {
		t := l.NextToken()
		tokens = append(tokens, t)
		if t.Type == EOF {
			break
		}
	}
	return tokens
}

func (l *Lexer) readIdentOrKeyword() Token {
	start := l.pos
	for l.pos < len(l.input) && (unicode.IsLetter(rune(l.input[l.pos])) || unicode.IsDigit(rune(l.input[l.pos])) || l.input[l.pos] == '_') {
		l.pos++
	}
	lit := l.input[start:l.pos]
	if tt, ok := keywords[strings.ToUpper(lit)]; ok {
		return Token{Type: tt, Literal: lit}
	}
	return Token{Type: IDENT, Literal: lit}
}

func (l *Lexer) readNumber() Token {
	start := l.pos
	for l.pos < len(l.input) && unicode.IsDigit(rune(l.input[l.pos])) {
		l.pos++
	}
	return Token{Type: NUMBER, Literal: l.input[start:l.pos]}
}

func (l *Lexer) readString() Token {
	l.pos++ // skip opening quote
	start := l.pos
	for l.pos < len(l.input) && l.input[l.pos] != '\'' {
		l.pos++
	}
	lit := l.input[start:l.pos]
	if l.pos < len(l.input) {
		l.pos++ // skip closing quote
	}
	return Token{Type: STRING, Literal: lit}
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) && unicode.IsSpace(rune(l.input[l.pos])) {
		l.pos++
	}
}
