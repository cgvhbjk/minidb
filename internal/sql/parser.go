package sql

import (
	"fmt"
	"strings"
)

type Parser struct {
	tokens []Token
	pos    int
}

func NewParser(input string) *Parser {
	return &Parser{tokens: NewLexer(input).Tokenize()}
}

func (p *Parser) Parse() (Statement, error) {
	switch p.peek().Type {
	case SELECT:
		return p.parseSelect()
	case INSERT:
		return p.parseInsert()
	case CREATE:
		return p.parseCreateTable()
	default:
		return nil, fmt.Errorf("parser: unexpected token %q", p.peek().Literal)
	}
}

func (p *Parser) parseSelect() (*SelectStmt, error) {
	p.advance() // SELECT
	stmt := &SelectStmt{}

	if p.peek().Type == ASTERISK {
		p.advance()
		stmt.Columns = []string{"*"}
	} else {
		for {
			tok := p.advance()
			if tok.Type != IDENT {
				return nil, fmt.Errorf("parser: expected column name, got %q", tok.Literal)
			}
			stmt.Columns = append(stmt.Columns, tok.Literal)
			if p.peek().Type != COMMA {
				break
			}
			p.advance()
		}
	}

	if err := p.expect(FROM); err != nil {
		return nil, err
	}
	tbl := p.advance()
	if tbl.Type != IDENT {
		return nil, fmt.Errorf("parser: expected table name, got %q", tbl.Literal)
	}
	stmt.Table = tbl.Literal

	if p.peek().Type == WHERE {
		p.advance()
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		stmt.Where = expr
	}
	return stmt, nil
}

func (p *Parser) parseInsert() (*InsertStmt, error) {
	p.advance() // INSERT
	if err := p.expect(INTO); err != nil {
		return nil, err
	}
	tbl := p.advance()
	if tbl.Type != IDENT {
		return nil, fmt.Errorf("parser: expected table name, got %q", tbl.Literal)
	}
	if err := p.expect(VALUES); err != nil {
		return nil, err
	}
	if err := p.expect(LPAREN); err != nil {
		return nil, err
	}
	stmt := &InsertStmt{Table: tbl.Literal}
	for p.peek().Type != RPAREN && p.peek().Type != EOF {
		expr, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}
		stmt.Values = append(stmt.Values, expr)
		if p.peek().Type == COMMA {
			p.advance()
		}
	}
	return stmt, p.expect(RPAREN)
}

func (p *Parser) parseCreateTable() (*CreateTableStmt, error) {
	p.advance() // CREATE
	if err := p.expect(TABLE); err != nil {
		return nil, err
	}
	tbl := p.advance()
	if tbl.Type != IDENT {
		return nil, fmt.Errorf("parser: expected table name, got %q", tbl.Literal)
	}
	if err := p.expect(LPAREN); err != nil {
		return nil, err
	}
	stmt := &CreateTableStmt{Table: tbl.Literal}
	for p.peek().Type != RPAREN && p.peek().Type != EOF {
		name := p.advance()
		if name.Type != IDENT {
			return nil, fmt.Errorf("parser: expected column name, got %q", name.Literal)
		}
		colType := p.advance()
		if colType.Type != IDENT {
			return nil, fmt.Errorf("parser: expected column type, got %q", colType.Literal)
		}
		stmt.Columns = append(stmt.Columns, ColumnDef{
			Name: name.Literal,
			Type: strings.ToUpper(colType.Literal),
		})
		if p.peek().Type == COMMA {
			p.advance()
		}
	}
	return stmt, p.expect(RPAREN)
}

func (p *Parser) parseExpr() (Expr, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	switch p.peek().Type {
	case EQ, NEQ, LT, GT, LTE, GTE:
		op := p.advance().Literal
		right, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}
		return &BinaryExpr{Left: left, Op: op, Right: right}, nil
	}
	return left, nil
}

func (p *Parser) parsePrimary() (Expr, error) {
	tok := p.advance()
	switch tok.Type {
	case IDENT:
		return &IdentExpr{Name: tok.Literal}, nil
	case NUMBER, STRING:
		return &LiteralExpr{Value: tok.Literal}, nil
	default:
		return nil, fmt.Errorf("parser: unexpected token %q in expression", tok.Literal)
	}
}

func (p *Parser) peek() Token {
	if p.pos >= len(p.tokens) {
		return Token{Type: EOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) advance() Token {
	tok := p.peek()
	p.pos++
	return tok
}

func (p *Parser) expect(tt TokenType) error {
	tok := p.advance()
	if tok.Type != tt {
		return fmt.Errorf("parser: expected token type %v, got %q", tt, tok.Literal)
	}
	return nil
}
