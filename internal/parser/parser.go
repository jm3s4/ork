package parser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ju4n97/ork/internal/lexer"
)

// Parse lexes and parses an .ork source file into an AST.
func Parse(filename string, src []byte) (*File, error) {
	tokens, err := lexer.Tokenize(filename, string(src))
	if err != nil {
		return nil, err
	}
	p := &parser{tokens: tokens}
	return p.parseFile()
}

type parser struct {
	tokens []lexer.Token
	pos    int
}

func (p *parser) peek() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.Token{Kind: lexer.EOF}
	}
	return p.tokens[p.pos]
}

func (p *parser) peekN(n int) lexer.Token {
	i := p.pos + n
	if i >= len(p.tokens) {
		return lexer.Token{Kind: lexer.EOF}
	}
	return p.tokens[i]
}

func (p *parser) next() lexer.Token {
	tok := p.peek()
	if tok.Kind != lexer.EOF {
		p.pos++
	}
	return tok
}

func (p *parser) expect(kind lexer.Kind) (lexer.Token, error) {
	tok := p.next()
	if tok.Kind != kind {
		return tok, fmt.Errorf("%s: expected %s, got %q", tok.Pos, lexer.KindName(kind), tok.Text)
	}
	return tok, nil
}

func (p *parser) expectKW(kw string) (lexer.Token, error) {
	tok := p.next()
	if tok.Kind != lexer.Ident || tok.Text != kw {
		return tok, fmt.Errorf("%s: expected %q, got %q", tok.Pos, kw, tok.Text)
	}
	return tok, nil
}

func (p *parser) at(k lexer.Kind) bool { return p.peek().Kind == k }
func (p *parser) atKW(kw string) bool  { t := p.peek(); return t.Kind == lexer.Ident && t.Text == kw }

// parseDottedIdent parses "foo" or "foo.bar.baz".
func (p *parser) parseDottedIdent() (string, error) {
	tok, err := p.expect(lexer.Ident)
	if err != nil {
		return "", err
	}
	parts := []string{tok.Text}
	for p.at(lexer.Dot) && p.peekN(1).Kind == lexer.Ident {
		p.next() // .
		parts = append(parts, p.next().Text)
	}
	return strings.Join(parts, "."), nil
}

// --- Top level ---

func (p *parser) parseFile() (*File, error) {
	f := &File{}

	for p.atKW("import") {
		imp, err := p.parseImport()
		if err != nil {
			return nil, err
		}
		f.Imports = append(f.Imports, imp)
	}

	for p.atKW("const") {
		c, err := p.parseConst()
		if err != nil {
			return nil, err
		}
		f.Constants = append(f.Constants, c)
	}

	for p.atKW("fn") {
		fn, err := p.parseFunc()
		if err != nil {
			return nil, err
		}
		f.Functions = append(f.Functions, fn)
	}

	if !p.at(lexer.EOF) {
		tok := p.peek()
		return nil, fmt.Errorf("%s: unexpected %q (expected fn, import, or const)", tok.Pos, tok.Text)
	}
	return f, nil
}

func (p *parser) parseImport() (ImportDecl, error) {
	pos := p.peek().Pos
	p.next() // import
	name, err := p.expect(lexer.Ident)
	if err != nil {
		return ImportDecl{}, err
	}
	if _, err := p.expect(lexer.Semi); err != nil {
		return ImportDecl{}, err
	}
	return ImportDecl{Module: name.Text, Pos: pos}, nil
}

func (p *parser) parseConst() (ConstDecl, error) {
	pos := p.peek().Pos
	p.next() // const
	name, err := p.expect(lexer.Ident)
	if err != nil {
		return ConstDecl{}, err
	}
	if _, err := p.expect(lexer.Assign); err != nil {
		return ConstDecl{}, err
	}
	if p.atKW("env") {
		p.next()
		if _, err := p.expect(lexer.LParen); err != nil {
			return ConstDecl{}, err
		}
		val, err := p.expect(lexer.String)
		if err != nil {
			return ConstDecl{}, err
		}
		if _, err := p.expect(lexer.RParen); err != nil {
			return ConstDecl{}, err
		}
		if _, err := p.expect(lexer.Semi); err != nil {
			return ConstDecl{}, err
		}
		return ConstDecl{Name: name.Text, Value: val.Text, IsEnv: true, Pos: pos}, nil
	}
	val, err := p.expect(lexer.String)
	if err != nil {
		return ConstDecl{}, err
	}
	if _, err := p.expect(lexer.Semi); err != nil {
		return ConstDecl{}, err
	}
	return ConstDecl{Name: name.Text, Value: val.Text, Pos: pos}, nil
}

func (p *parser) parseFunc() (FuncDecl, error) {
	pos := p.peek().Pos
	p.next() // fn
	name, err := p.expect(lexer.Ident)
	if err != nil {
		return FuncDecl{}, err
	}
	if _, err := p.expect(lexer.LParen); err != nil {
		return FuncDecl{}, err
	}
	if _, err := p.expect(lexer.RParen); err != nil {
		return FuncDecl{}, err
	}
	body, err := p.parseBody()
	if err != nil {
		return FuncDecl{}, err
	}
	return FuncDecl{Name: name.Text, Body: body, Pos: pos}, nil
}

func (p *parser) parseBody() ([]Stmt, error) {
	if _, err := p.expect(lexer.LBrace); err != nil {
		return nil, err
	}
	var stmts []Stmt
	for !p.at(lexer.RBrace) && !p.at(lexer.EOF) {
		s, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, s)
	}
	if _, err := p.expect(lexer.RBrace); err != nil {
		return nil, err
	}
	return stmts, nil
}

// --- Statement dispatch ---

func (p *parser) parseStmt() (Stmt, error) {
	pos := p.peek().Pos
	tok := p.peek()

	if tok.Kind != lexer.Ident {
		return Stmt{}, fmt.Errorf("%s: expected statement, got %q", tok.Pos, tok.Text)
	}

	switch tok.Text {
	case "let":
		s, err := p.parseLet()
		return Stmt{Pos: pos, Let: s}, err
	case "call":
		s, err := p.parseCallStmt()
		return Stmt{Pos: pos, Call: s}, err
	case "exit":
		s, err := p.parseExit()
		return Stmt{Pos: pos, Exit: s}, err
	case "branch":
		s, err := p.parseBranch()
		return Stmt{Pos: pos, Branch: s}, err
	case "retry":
		s, err := p.parseRetry()
		return Stmt{Pos: pos, Retry: s}, err
	case "extract":
		s, err := p.parseExtractBlock()
		return Stmt{Pos: pos, Block: s}, err
	default:
		// Check for <ident>.send { ... } pattern (session.send).
		if p.peekN(1).Kind == lexer.Dot && p.peekN(2).Kind == lexer.Ident && p.peekN(2).Text == "send" {
			s, err := p.parseSendBlock()
			return Stmt{Pos: pos, Block: s}, err
		}
		// Check for <ident>.<method> pattern (module.method blocks).
		if p.peekN(1).Kind == lexer.Dot {
			s, err := p.parseModuleBlock()
			return Stmt{Pos: pos, Block: s}, err
		}
		return Stmt{}, fmt.Errorf("%s: unknown statement %q", tok.Pos, tok.Text)
	}
}

// --- Control flow ---

func (p *parser) parseLet() (*LetStmt, error) {
	p.next() // let
	name, err := p.expect(lexer.Ident)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.Assign); err != nil {
		return nil, err
	}
	val, err := p.expect(lexer.String)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.Semi); err != nil {
		return nil, err
	}
	return &LetStmt{Name: name.Text, Value: val.Text}, nil
}

func (p *parser) parseCallStmt() (*CallStmt, error) {
	p.next() // call
	name, err := p.expect(lexer.Ident)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.LParen); err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.RParen); err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.Semi); err != nil {
		return nil, err
	}
	return &CallStmt{Function: name.Text}, nil
}

func (p *parser) parseExit() (*ExitStmt, error) {
	p.next() // exit
	if _, err := p.expect(lexer.LParen); err != nil {
		return nil, err
	}
	msg, err := p.expect(lexer.String)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.RParen); err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.Semi); err != nil {
		return nil, err
	}
	return &ExitStmt{Message: msg.Text}, nil
}

func (p *parser) parseBranch() (*BranchStmt, error) {
	p.next() // branch
	variable, err := p.parseDottedIdent()
	if err != nil {
		return nil, err
	}

	if p.atKW("exists") {
		p.next()
		body, err := p.parseBody()
		if err != nil {
			return nil, err
		}
		return &BranchStmt{Variable: variable, Mode: BranchExists, Body: body}, nil
	}
	if p.atKW("not_exists") {
		p.next()
		body, err := p.parseBody()
		if err != nil {
			return nil, err
		}
		return &BranchStmt{Variable: variable, Mode: BranchNotExists, Body: body}, nil
	}

	if _, err := p.expect(lexer.LBrace); err != nil {
		return nil, err
	}
	stmt := &BranchStmt{Variable: variable, Mode: BranchMatch}
	for !p.at(lexer.RBrace) && !p.at(lexer.EOF) {
		if p.atKW("case") {
			pos := p.peek().Pos
			p.next()
			val, err := p.expect(lexer.String)
			if err != nil {
				return nil, err
			}
			body, err := p.parseBody()
			if err != nil {
				return nil, err
			}
			stmt.Cases = append(stmt.Cases, CaseClause{Value: val.Text, Body: body, Pos: pos})
		} else if p.atKW("default") {
			pos := p.peek().Pos
			p.next()
			body, err := p.parseBody()
			if err != nil {
				return nil, err
			}
			stmt.Default = &DefaultClause{Body: body, Pos: pos}
		} else {
			tok := p.peek()
			return nil, fmt.Errorf("%s: expected 'case' or 'default', got %q", tok.Pos, tok.Text)
		}
	}
	if _, err := p.expect(lexer.RBrace); err != nil {
		return nil, err
	}
	return stmt, nil
}

func (p *parser) parseRetry() (*RetryStmt, error) {
	p.next() // retry
	countTok, err := p.expect(lexer.Int)
	if err != nil {
		return nil, err
	}
	count, _ := strconv.Atoi(countTok.Text)
	if _, err := p.expectKW("when"); err != nil {
		return nil, err
	}
	left, err := p.parseDottedIdent()
	if err != nil {
		return nil, err
	}
	opTok := p.next()
	op := opTok.Text
	switch opTok.Kind {
	case lexer.Eq, lexer.Neq, lexer.Gt, lexer.Lt, lexer.Gte, lexer.Lte:
		// ok
	default:
		return nil, fmt.Errorf("%s: expected comparison operator, got %q", opTok.Pos, opTok.Text)
	}
	right, err := p.expect(lexer.String)
	if err != nil {
		return nil, err
	}
	body, err := p.parseBody()
	if err != nil {
		return nil, err
	}
	return &RetryStmt{MaxAttempts: count, Left: left, Op: op, Right: right.Text, Body: body}, nil
}

// --- Stdlib blocks (generic parse) ---

// parseModuleBlock handles: module.method name? { ... }
// Examples: message.static { ... }, http.get professionals { ... }, llm.classify intent { ... }
func (p *parser) parseModuleBlock() (*BlockStmt, error) {
	module := p.next() // module ident
	if _, err := p.expect(lexer.Dot); err != nil {
		return nil, err
	}
	method := p.next() // method ident
	kind := module.Text + "." + method.Text

	// HTTP methods are uppercased in the kind for clarity.
	if module.Text == "http" {
		kind = "http." + strings.ToUpper(method.Text)
	}

	// Optional name before the brace.
	var name string
	if p.at(lexer.Ident) {
		name = p.next().Text
	}

	bs := &BlockStmt{
		Kind:   kind,
		Name:   name,
		Fields: make(map[string]string),
		Array:  make(map[string][]string),
		Sub:    make(map[string]map[string]string),
	}

	if _, err := p.expect(lexer.LBrace); err != nil {
		return nil, err
	}

	if err := p.parseBlockFields(bs); err != nil {
		return nil, err
	}

	if _, err := p.expect(lexer.RBrace); err != nil {
		return nil, err
	}

	return bs, nil
}

// parseExtractBlock handles: extract name { schema { ... } status_key = "..."; }
func (p *parser) parseExtractBlock() (*BlockStmt, error) {
	p.next() // extract
	name, err := p.expect(lexer.Ident)
	if err != nil {
		return nil, err
	}
	bs := &BlockStmt{
		Kind:   "extract",
		Name:   name.Text,
		Fields: make(map[string]string),
		Array:  make(map[string][]string),
		Sub:    make(map[string]map[string]string),
	}
	if _, err := p.expect(lexer.LBrace); err != nil {
		return nil, err
	}

	for !p.at(lexer.RBrace) && !p.at(lexer.EOF) {
		if p.atKW("schema") {
			p.next()
			if _, err := p.expect(lexer.LBrace); err != nil {
				return nil, err
			}
			for !p.at(lexer.RBrace) && !p.at(lexer.EOF) {
				sf, err := p.parseSchemaField()
				if err != nil {
					return nil, err
				}
				bs.Schema = append(bs.Schema, sf)
			}
			if _, err := p.expect(lexer.RBrace); err != nil {
				return nil, err
			}
		} else {
			key := p.next()
			if _, err := p.expect(lexer.Assign); err != nil {
				return nil, err
			}
			val, err := p.parseValueExpr()
			if err != nil {
				return nil, err
			}
			bs.Fields[key.Text] = val
			if _, err := p.expect(lexer.Semi); err != nil {
				return nil, err
			}
		}
	}

	if _, err := p.expect(lexer.RBrace); err != nil {
		return nil, err
	}
	return bs, nil
}

func (p *parser) parseSchemaField() (SchemaField, error) {
	pos := p.peek().Pos
	name, err := p.expect(lexer.Ident)
	if err != nil {
		return SchemaField{}, err
	}
	fields, err := p.parseFieldBlock()
	if err != nil {
		return SchemaField{}, err
	}
	return SchemaField{Name: name.Text, Fields: fields, Pos: pos}, nil
}

// parseSendBlock handles: name.send { ... }
func (p *parser) parseSendBlock() (*BlockStmt, error) {
	session := p.next() // session name
	p.next()            // .
	p.next()            // send

	bs := &BlockStmt{
		Kind:   "session.send",
		Name:   session.Text,
		Fields: make(map[string]string),
		Array:  make(map[string][]string),
		Sub:    make(map[string]map[string]string),
	}

	if _, err := p.expect(lexer.LBrace); err != nil {
		return nil, err
	}
	if err := p.parseBlockFields(bs); err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.RBrace); err != nil {
		return nil, err
	}
	return bs, nil
}

// parseBlockFields fills a BlockStmt with key=value, key=[...], or sub-blocks.
func (p *parser) parseBlockFields(bs *BlockStmt) error {
	for !p.at(lexer.RBrace) && !p.at(lexer.EOF) {
		key := p.peek()
		if key.Kind == lexer.Ident || key.Kind == lexer.String {
			keyText := p.next().Text

			// Sub-block: headers { ... }
			if p.at(lexer.LBrace) {
				fields, err := p.parseFieldBlock()
				if err != nil {
					return err
				}
				bs.Sub[keyText] = fields
				continue
			}

			if _, err := p.expect(lexer.Assign); err != nil {
				return err
			}

			// Array: labels = ["a", "b"];
			if p.at(lexer.LBracket) {
				arr, err := p.parseStringArray()
				if err != nil {
					return err
				}
				bs.Array[keyText] = arr
				if _, err := p.expect(lexer.Semi); err != nil {
					return err
				}
				continue
			}

			// Scalar value.
			val, err := p.parseValueExpr()
			if err != nil {
				return err
			}
			bs.Fields[keyText] = val
			if _, err := p.expect(lexer.Semi); err != nil {
				return err
			}
		} else {
			return fmt.Errorf("%s: expected field name, got %q", key.Pos, key.Text)
		}
	}
	return nil
}

// parseFieldBlock parses { key = value; ... } into a map.
func (p *parser) parseFieldBlock() (map[string]string, error) {
	if _, err := p.expect(lexer.LBrace); err != nil {
		return nil, err
	}
	fields := make(map[string]string)
	for !p.at(lexer.RBrace) && !p.at(lexer.EOF) {
		key := p.next()
		if _, err := p.expect(lexer.Assign); err != nil {
			return nil, err
		}
		val, err := p.parseValueExpr()
		if err != nil {
			return nil, err
		}
		fields[key.Text] = val
		if _, err := p.expect(lexer.Semi); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(lexer.RBrace); err != nil {
		return nil, err
	}
	return fields, nil
}

// parseValueExpr parses a string literal, integer, boolean, or dotted identifier.
func (p *parser) parseValueExpr() (string, error) {
	tok := p.peek()
	switch tok.Kind {
	case lexer.String:
		p.next()
		return tok.Text, nil
	case lexer.Int:
		p.next()
		return tok.Text, nil
	case lexer.Ident:
		if tok.Text == "true" || tok.Text == "false" {
			p.next()
			return tok.Text, nil
		}
		return p.parseDottedIdent()
	default:
		return "", fmt.Errorf("%s: expected value, got %q", tok.Pos, tok.Text)
	}
}

func (p *parser) parseStringArray() ([]string, error) {
	if _, err := p.expect(lexer.LBracket); err != nil {
		return nil, err
	}
	var items []string
	for !p.at(lexer.RBracket) && !p.at(lexer.EOF) {
		tok, err := p.expect(lexer.String)
		if err != nil {
			return nil, err
		}
		items = append(items, tok.Text)
		if p.at(lexer.Comma) {
			p.next()
		}
	}
	if _, err := p.expect(lexer.RBracket); err != nil {
		return nil, err
	}
	return items, nil
}
