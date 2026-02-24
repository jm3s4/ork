package lexer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kind discriminates token types.
type Kind int

// Predefined token kinds.
const (
	Ident    Kind = iota + 1 // identifiers and keywords
	String                   // "double quoted"
	Int                      // 42
	LBrace                   // {
	RBrace                   // }
	LParen                   // (
	RParen                   // )
	LBracket                 // [
	RBracket                 // ]
	Semi                     // ;
	Comma                    // ,
	Dot                      // .
	Assign                   // =
	Eq                       // ==
	Neq                      // !=
	Gt                       // >
	Lt                       // <
	Gte                      // >=
	Lte                      // <=
	EOF
)

// Token is a single lexical unit.
type Token struct {
	Kind Kind
	Text string
	Pos  Pos
}

// Pos is a source location.
type Pos struct {
	File   string
	Line   int
	Column int
}

func (p Pos) String() string {
	if p.File != "" {
		return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Column)
	}
	return fmt.Sprintf("%d:%d", p.Line, p.Column)
}

// Tokenize lexes the source and returns all tokens ending with EOF.
func Tokenize(file, src string) ([]Token, error) {
	l := &state{file: file, src: src, line: 1, col: 1}
	return l.scan()
}

// KindName returns a human-readable name for a token kind.
func KindName(k Kind) string {
	switch k {
	case Ident:
		return "identifier"
	case String:
		return "string"
	case Int:
		return "integer"
	case LBrace:
		return "'{'"
	case RBrace:
		return "'}'"
	case LParen:
		return "'('"
	case RParen:
		return "')'"
	case LBracket:
		return "'['"
	case RBracket:
		return "']'"
	case Semi:
		return "';'"
	case Comma:
		return "','"
	case Dot:
		return "'.'"
	case Assign:
		return "'='"
	case Eq:
		return "'=='"
	case Neq:
		return "'!='"
	case EOF:
		return "end of file"
	default:
		return "token"
	}
}

type state struct {
	file   string
	src    string
	pos    int
	line   int
	col    int
	tokens []Token
}

func (s *state) scan() ([]Token, error) {
	for s.pos < len(s.src) {
		s.skipWhitespaceAndComments()
		if s.pos >= len(s.src) {
			break
		}

		ch := s.peek()

		switch {
		case ch == '"':
			if err := s.scanString(); err != nil {
				return nil, err
			}
		case isDigit(ch):
			s.scanInt()
		case isIdentStart(ch):
			s.scanIdent()
		case ch == '{':
			s.emit1(LBrace, "{")
		case ch == '}':
			s.emit1(RBrace, "}")
		case ch == '(':
			s.emit1(LParen, "(")
		case ch == ')':
			s.emit1(RParen, ")")
		case ch == '[':
			s.emit1(LBracket, "[")
		case ch == ']':
			s.emit1(RBracket, "]")
		case ch == ';':
			s.emit1(Semi, ";")
		case ch == ',':
			s.emit1(Comma, ",")
		case ch == '.':
			s.emit1(Dot, ".")
		case ch == '=' && s.peekAt(1) == '=':
			s.emitN(Eq, "==", 2)
		case ch == '!' && s.peekAt(1) == '=':
			s.emitN(Neq, "!=", 2)
		case ch == '>' && s.peekAt(1) == '=':
			s.emitN(Gte, ">=", 2)
		case ch == '<' && s.peekAt(1) == '=':
			s.emitN(Lte, "<=", 2)
		case ch == '>':
			s.emit1(Gt, ">")
		case ch == '<':
			s.emit1(Lt, "<")
		case ch == '=':
			s.emit1(Assign, "=")
		default:
			return nil, fmt.Errorf("%s: unexpected character %q", s.position(), string(ch))
		}
	}

	s.tokens = append(s.tokens, Token{Kind: EOF, Pos: s.position()})
	return s.tokens, nil
}

func (s *state) skipWhitespaceAndComments() {
	for s.pos < len(s.src) {
		ch := s.peek()
		if ch == '/' && s.peekAt(1) == '/' {
			for s.pos < len(s.src) && s.peek() != '\n' {
				s.advance()
			}
			continue
		}
		if unicode.IsSpace(ch) {
			s.advance()
			continue
		}
		break
	}
}

func (s *state) scanString() error {
	pos := s.position()
	s.advance() // opening "

	var b strings.Builder
	for s.pos < len(s.src) {
		ch := s.peek()
		if ch == '"' {
			s.advance()
			s.tokens = append(s.tokens, Token{Kind: String, Text: b.String(), Pos: pos})
			return nil
		}
		if ch == '\\' {
			s.advance()
			if s.pos >= len(s.src) {
				return fmt.Errorf("%s: unterminated string escape", pos)
			}
			switch esc := s.peek(); esc {
			case '"', '\\':
				b.WriteRune(esc)
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte('\\')
				b.WriteRune(esc)
			}
			s.advance()
			continue
		}
		b.WriteRune(ch)
		s.advance()
	}
	return fmt.Errorf("%s: unterminated string", pos)
}

func (s *state) scanInt() {
	pos := s.position()
	start := s.pos
	for s.pos < len(s.src) && isDigit(s.peek()) {
		s.advance()
	}
	s.tokens = append(s.tokens, Token{Kind: Int, Text: s.src[start:s.pos], Pos: pos})
}

func (s *state) scanIdent() {
	pos := s.position()
	start := s.pos
	for s.pos < len(s.src) && isIdentCont(s.peek()) {
		s.advance()
	}
	s.tokens = append(s.tokens, Token{Kind: Ident, Text: s.src[start:s.pos], Pos: pos})
}

func (s *state) emit1(k Kind, text string) {
	s.tokens = append(s.tokens, Token{Kind: k, Text: text, Pos: s.position()})
	s.advance()
}

func (s *state) emitN(k Kind, text string, n int) {
	s.tokens = append(s.tokens, Token{Kind: k, Text: text, Pos: s.position()})
	for i := 0; i < n; i++ {
		s.advance()
	}
}

func (s *state) peek() rune {
	r, _ := utf8.DecodeRuneInString(s.src[s.pos:])
	return r
}

func (s *state) peekAt(offset int) rune {
	p := s.pos + offset
	if p >= len(s.src) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(s.src[p:])
	return r
}

func (s *state) advance() {
	if s.pos >= len(s.src) {
		return
	}
	r, size := utf8.DecodeRuneInString(s.src[s.pos:])
	if r == '\n' {
		s.line++
		s.col = 1
	} else {
		s.col++
	}
	s.pos += size
}

func (s *state) position() Pos {
	return Pos{File: s.file, Line: s.line, Column: s.col}
}

func isDigit(r rune) bool      { return r >= '0' && r <= '9' }
func isIdentStart(r rune) bool { return r == '_' || unicode.IsLetter(r) }
func isIdentCont(r rune) bool  { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
