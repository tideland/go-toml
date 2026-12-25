package toml

// Copyright (C) 2024 Frank Mueller / Tideland / Oldenburg / Germany
//
// All rights reserved. Use of this source code is governed
// by the new BSD license.

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// TokenKind represents the type of a token.
type TokenKind int

const (
	// TokenEOF indicates end of file.
	TokenEOF TokenKind = iota
	// TokenKey represents a key (bare, quoted, or dotted).
	TokenKey
	// TokenEquals represents the '=' character.
	TokenEquals
	// TokenString represents a string value.
	TokenString
	// TokenInteger represents an integer value.
	TokenInteger
	// TokenFloat represents a float value.
	TokenFloat
	// TokenBoolean represents a boolean value.
	TokenBoolean
	// TokenDatetime represents a datetime value.
	TokenDatetime
	// TokenLeftBracket represents '['.
	TokenLeftBracket
	// TokenRightBracket represents ']'.
	TokenRightBracket
	// TokenLeftBrace represents '{'.
	TokenLeftBrace
	// TokenRightBrace represents '}'.
	TokenRightBrace
	// TokenComma represents ','.
	TokenComma
	// TokenDot represents '.'.
	TokenDot
	// TokenNewline represents a newline.
	TokenNewline
)

// String returns the string representation of the token kind.
func (tk TokenKind) String() string {
	switch tk {
	case TokenEOF:
		return "EOF"
	case TokenKey:
		return "Key"
	case TokenEquals:
		return "Equals"
	case TokenString:
		return "String"
	case TokenInteger:
		return "Integer"
	case TokenFloat:
		return "Float"
	case TokenBoolean:
		return "Boolean"
	case TokenDatetime:
		return "Datetime"
	case TokenLeftBracket:
		return "LeftBracket"
	case TokenRightBracket:
		return "RightBracket"
	case TokenLeftBrace:
		return "LeftBrace"
	case TokenRightBrace:
		return "RightBrace"
	case TokenComma:
		return "Comma"
	case TokenDot:
		return "Dot"
	case TokenNewline:
		return "Newline"
	default:
		return "Unknown"
	}
}

// Token represents a lexical token in TOML.
type Token struct {
	Kind  TokenKind
	Value string
	Line  int
	Col   int
	start int
	// multiline marks strings delimited by triple quotes.
	multiline bool
}

// String returns the string representation of the token.
func (t Token) String() string {
	return fmt.Sprintf("%s(%q) at %d:%d", t.Kind, t.Value, t.Line, t.Col)
}

// Lexer tokenizes TOML input.
type Lexer struct {
	input []rune
	pos   int
	line  int
	col   int
}

// NewLexer creates a new lexer for the given input.
func NewLexer(input string) *Lexer {
	return &Lexer{
		input: []rune(input),
		pos:   0,
		line:  1,
		col:   1,
	}
}

// NextToken returns the next token from the input.
func (l *Lexer) NextToken() (Token, error) {
	l.skipWhitespace()

	// Skip comments
	for l.peek() == '#' {
		if err := l.skipComment(); err != nil {
			return Token{}, err
		}
		l.skipWhitespace()
	}

	if l.isEOF() {
		return Token{Kind: TokenEOF, Line: l.line, Col: l.col, start: l.pos}, nil
	}

	start := l.pos

	// Save position for token
	line, col := l.line, l.col
	tok, err := l.scanToken(line, col)
	tok.start = start
	return tok, err
}

// scanToken scans the token at the current position.
func (l *Lexer) scanToken(line, col int) (Token, error) {

	ch := l.peek()

	// Single character tokens
	switch ch {
	case '\n':
		l.advance()
		return Token{Kind: TokenNewline, Value: "\n", Line: line, Col: col}, nil
	case '=':
		l.advance()
		return Token{Kind: TokenEquals, Value: "=", Line: line, Col: col}, nil
	case '[':
		l.advance()
		return Token{Kind: TokenLeftBracket, Value: "[", Line: line, Col: col}, nil
	case ']':
		l.advance()
		return Token{Kind: TokenRightBracket, Value: "]", Line: line, Col: col}, nil
	case '{':
		l.advance()
		return Token{Kind: TokenLeftBrace, Value: "{", Line: line, Col: col}, nil
	case '}':
		l.advance()
		return Token{Kind: TokenRightBrace, Value: "}", Line: line, Col: col}, nil
	case ',':
		l.advance()
		return Token{Kind: TokenComma, Value: ",", Line: line, Col: col}, nil
	case '.':
		l.advance()
		return Token{Kind: TokenDot, Value: ".", Line: line, Col: col}, nil
	}

	// String values
	if ch == '"' || ch == '\'' {
		return l.scanString(line, col)
	}

	// Numbers, booleans, datetimes, or keys
	if isLetter(ch) || ch == '_' {
		return l.scanKeyOrKeyword(line, col)
	}

	// Special handling for +/- with inf/nan
	if (ch == '+' || ch == '-') && !l.isEOF() {
		next := l.peekAhead(1)
		if next == 'i' || next == 'n' {
			// Could be +inf, -inf, +nan, -nan
			return l.scanKeyOrKeyword(line, col)
		}
		return l.scanNumber(line, col)
	}

	if isDigit(ch) {
		return l.scanNumber(line, col)
	}

	return Token{}, NewErrorWithLocation("lexer", "", line, col,
		fmt.Errorf("unexpected character: %q", ch), ErrSyntax)
}

// rescanAsKey rewinds to the start of tok and scans a bare key
// instead. It reports false, leaving the lexer untouched, if no bare
// key starts there.
func (l *Lexer) rescanAsKey(tok Token) (Token, bool) {
	pos, line, col := l.pos, l.line, l.col
	l.pos, l.line, l.col = tok.start, tok.Line, tok.Col

	var value strings.Builder
	for !l.isEOF() {
		ch := l.peek()
		if !isLetter(ch) && !isDigit(ch) && ch != '_' && ch != '-' {
			break
		}
		value.WriteRune(l.advance())
	}

	if value.Len() == 0 {
		l.pos, l.line, l.col = pos, line, col
		return tok, false
	}
	return Token{Kind: TokenKey, Value: value.String(), Line: tok.Line, Col: tok.Col, start: tok.start}, true
}

// peek returns the current character without advancing.
func (l *Lexer) peek() rune {
	if l.isEOF() {
		return 0
	}
	return l.input[l.pos]
}

// peekAhead looks ahead n characters without advancing.
func (l *Lexer) peekAhead(n int) rune {
	pos := l.pos + n
	if pos >= len(l.input) {
		return 0
	}
	return l.input[pos]
}

// advance moves to the next character.
func (l *Lexer) advance() rune {
	if l.isEOF() {
		return 0
	}
	ch := l.input[l.pos]
	l.pos++
	if ch == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return ch
}

// isEOF checks if we've reached the end of input.
func (l *Lexer) isEOF() bool {
	return l.pos >= len(l.input)
}

// skipWhitespace skips whitespace characters (except newlines).
func (l *Lexer) skipWhitespace() {
	for !l.isEOF() {
		ch := l.peek()
		if ch == ' ' || ch == '\t' || (ch == '\r' && l.peekAhead(1) == '\n') {
			l.advance()
		} else {
			break
		}
	}
}

// skipComment skips from # to end of line. Control characters other
// than tab and a CR before the LF are not allowed.
func (l *Lexer) skipComment() error {
	line, col := l.line, l.col
	for !l.isEOF() && l.peek() != '\n' {
		ch := l.peek()
		if isControl(ch) && (ch != '\r' || l.peekAhead(1) != '\n') {
			return NewErrorWithLocation("lexer", "", line, col,
				fmt.Errorf("control character %U in comment", ch), ErrSyntax)
		}
		l.advance()
	}
	return nil
}

// scanString scans a string value (basic, literal, or multi-line).
func (l *Lexer) scanString(line, col int) (Token, error) {
	quote := l.advance() // Consume opening quote

	// Check for multi-line string (""" or ''')
	if l.peek() == quote && l.peekAhead(1) == quote {
		l.advance() // Second quote
		l.advance() // Third quote
		return l.scanMultilineString(quote, line, col)
	}

	var value strings.Builder
	for !l.isEOF() {
		ch := l.peek()

		if ch == quote {
			l.advance() // Consume closing quote
			return Token{Kind: TokenString, Value: value.String(), Line: line, Col: col}, nil
		}

		if ch == '\n' {
			return Token{}, NewErrorWithLocation("lexer", "", line, col,
				fmt.Errorf("unclosed string"), ErrSyntax)
		}

		if isControl(ch) {
			return Token{}, NewErrorWithLocation("lexer", "", line, col,
				fmt.Errorf("control character %U in string", ch), ErrSyntax)
		}

		if ch == '\\' && quote == '"' {
			// Handle escape sequences in basic strings
			l.advance() // Consume backslash
			escaped, err := l.scanEscape(line, col)
			if err != nil {
				return Token{}, err
			}
			value.WriteString(escaped)
		} else {
			value.WriteRune(ch)
			l.advance()
		}
	}

	return Token{}, NewErrorWithLocation("lexer", "", line, col,
		fmt.Errorf("unclosed string"), ErrSyntax)
}

// scanMultilineString scans a multi-line string.
func (l *Lexer) scanMultilineString(quote rune, line, col int) (Token, error) {
	var value strings.Builder

	// Skip first newline if present
	if l.peek() == '\r' && l.peekAhead(1) == '\n' {
		l.advance()
	}
	if l.peek() == '\n' {
		l.advance()
	}

	for !l.isEOF() {
		ch := l.peek()

		// Check for closing """ or '''. Up to two more quotes directly
		// before the delimiter belong to the content.
		if ch == quote && l.peekAhead(1) == quote && l.peekAhead(2) == quote {
			run := 3
			for l.peekAhead(run) == quote {
				run++
			}
			if run > 5 {
				return Token{}, NewErrorWithLocation("lexer", "", line, col,
					fmt.Errorf("too many quotes in multi-line string"), ErrSyntax)
			}
			for i := 0; i < run-3; i++ {
				value.WriteRune(quote)
			}
			for i := 0; i < run; i++ {
				l.advance()
			}
			return Token{Kind: TokenString, Value: value.String(), Line: line, Col: col, multiline: true}, nil
		}

		if isControl(ch) && ch != '\n' && ch != '\r' {
			return Token{}, NewErrorWithLocation("lexer", "", line, col,
				fmt.Errorf("control character %U in string", ch), ErrSyntax)
		}

		if ch == '\\' && quote == '"' {
			// Handle escape sequences in multi-line basic strings
			l.advance() // Consume backslash

			// Line ending backslash (optionally followed by blanks) trims whitespace
			n := 0
			for l.peekAhead(n) == ' ' || l.peekAhead(n) == '\t' {
				n++
			}
			if l.peekAhead(n) == '\n' || (l.peekAhead(n) == '\r' && l.peekAhead(n+1) == '\n') {
				for ; n > 0; n-- {
					l.advance()
				}
				// Skip following whitespace
				for !l.isEOF() && (l.peek() == ' ' || l.peek() == '\t' || l.peek() == '\n' || l.peek() == '\r') {
					l.advance()
				}
				continue
			}

			escaped, err := l.scanEscape(line, col)
			if err != nil {
				return Token{}, err
			}
			value.WriteString(escaped)
		} else {
			value.WriteRune(ch)
			l.advance()
		}
	}

	return Token{}, NewErrorWithLocation("lexer", "", line, col,
		fmt.Errorf("unclosed multi-line string"), ErrSyntax)
}

// scanEscape scans an escape sequence.
func (l *Lexer) scanEscape(line, col int) (string, error) {
	if l.isEOF() {
		return "", NewErrorWithLocation("lexer", "", line, col,
			fmt.Errorf("incomplete escape sequence"), ErrSyntax)
	}

	ch := l.advance()
	switch ch {
	case 'b':
		return "\b", nil
	case 't':
		return "\t", nil
	case 'n':
		return "\n", nil
	case 'f':
		return "\f", nil
	case 'r':
		return "\r", nil
	case '"':
		return "\"", nil
	case '\\':
		return "\\", nil
	case 'u', 'U':
		digits := 4
		if ch == 'U' {
			digits = 8
		}
		var code rune
		for i := 0; i < digits; i++ {
			d, ok := hexValue(l.peek())
			if l.isEOF() || !ok {
				return "", NewErrorWithLocation("lexer", "", line, col,
					fmt.Errorf("invalid unicode escape sequence: \\%c needs %d hex digits", ch, digits), ErrSyntax)
			}
			l.advance()
			code = code<<4 | rune(d)
		}
		if !utf8.ValidRune(code) {
			return "", NewErrorWithLocation("lexer", "", line, col,
				fmt.Errorf("invalid unicode scalar value: U+%X", code), ErrSyntax)
		}
		return string(code), nil
	default:
		return "", NewErrorWithLocation("lexer", "", line, col,
			fmt.Errorf("invalid escape sequence: \\%c", ch), ErrSyntax)
	}
}

// isDigit reports whether ch is an ASCII digit.
func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}

// isLetter reports whether ch is an ASCII letter.
func isLetter(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

// isHexDigit reports whether ch is an ASCII hexadecimal digit.
func isHexDigit(ch rune) bool {
	_, ok := hexValue(ch)
	return ok
}

// hexValue returns the value of a hexadecimal digit.
func hexValue(ch rune) (int, bool) {
	switch {
	case ch >= '0' && ch <= '9':
		return int(ch - '0'), true
	case ch >= 'a' && ch <= 'f':
		return int(ch-'a') + 10, true
	case ch >= 'A' && ch <= 'F':
		return int(ch-'A') + 10, true
	}
	return 0, false
}

// isControl reports whether ch is a control character not allowed
// unescaped in strings (tab is allowed).
func isControl(ch rune) bool {
	return (ch < 0x20 && ch != '\t') || ch == 0x7f
}

// scanKeyOrKeyword scans a bare key or keyword (true, false, inf, nan).
func (l *Lexer) scanKeyOrKeyword(line, col int) (Token, error) {
	var value strings.Builder

	if l.peek() == '+' || l.peek() == '-' {
		value.WriteRune(l.advance())
	}

	for !l.isEOF() {
		ch := l.peek()
		if isLetter(ch) || isDigit(ch) || ch == '_' || ch == '-' {
			value.WriteRune(ch)
			l.advance()
		} else {
			break
		}
	}

	str := value.String()

	// Check for keywords
	switch str {
	case "true", "false":
		return Token{Kind: TokenBoolean, Value: str, Line: line, Col: col}, nil
	case "inf", "nan", "+inf", "-inf", "+nan", "-nan":
		return Token{Kind: TokenFloat, Value: str, Line: line, Col: col}, nil
	default:
		return Token{Kind: TokenKey, Value: str, Line: line, Col: col}, nil
	}
}

// scanNumber scans a number (integer, float, or datetime).
func (l *Lexer) scanNumber(line, col int) (Token, error) {
	var value strings.Builder
	hasDecimal := false
	hasExponent := false

	if l.looksLikeDatetime() {
		return l.scanDatetime(line, col)
	}

	// Handle sign
	if l.peek() == '+' || l.peek() == '-' {
		value.WriteRune(l.advance())
	}

	// Check for special prefixes (0x, 0o, 0b for hex, octal, binary)
	if l.peek() == '0' && !l.isEOF() {
		next := l.peekAhead(1)
		if next == 'x' || next == 'o' || next == 'b' {
			value.WriteRune(l.advance()) // 0
			value.WriteRune(l.advance()) // x, o, or b
			return l.scanSpecialInteger(value.String(), line, col)
		}
	}

	for !l.isEOF() {
		ch := l.peek()

		if isDigit(ch) {
			value.WriteRune(ch)
			l.advance()
		} else if ch == '_' {
			// Underscores are validated by the parser.
			value.WriteRune(ch)
			l.advance()
		} else if ch == '.' && !hasDecimal && !hasExponent {
			value.WriteRune(ch)
			l.advance()
			hasDecimal = true
		} else if (ch == 'e' || ch == 'E') && !hasExponent {
			value.WriteRune(ch)
			l.advance()
			hasExponent = true
			// Handle exponent sign
			if l.peek() == '+' || l.peek() == '-' {
				value.WriteRune(l.advance())
			}
		} else {
			break
		}
	}

	str := value.String()

	if hasDecimal || hasExponent {
		return Token{Kind: TokenFloat, Value: str, Line: line, Col: col}, nil
	}
	return Token{Kind: TokenInteger, Value: str, Line: line, Col: col}, nil
}

// scanSpecialInteger scans hex, octal, or binary integers.
func (l *Lexer) scanSpecialInteger(prefix string, line, col int) (Token, error) {
	var value strings.Builder
	value.WriteString(prefix)

	for !l.isEOF() {
		ch := l.peek()
		if isHexDigit(ch) {
			value.WriteRune(ch)
			l.advance()
		} else if ch == '_' {
			value.WriteRune(ch)
			l.advance()
		} else {
			break
		}
	}

	return Token{Kind: TokenInteger, Value: value.String(), Line: line, Col: col}, nil
}

// looksLikeDatetime checks for the start of a date (dddd-) or a time (dd:).
func (l *Lexer) looksLikeDatetime() bool {
	d := func(n int) bool { return isDigit(l.peekAhead(n)) }
	if d(0) && d(1) && l.peekAhead(2) == ':' {
		return true
	}
	return d(0) && d(1) && d(2) && d(3) && l.peekAhead(4) == '-'
}

// scanDatetime scans a date, time, or date-time value. The parser
// validates the exact format.
func (l *Lexer) scanDatetime(line, col int) (Token, error) {
	var value strings.Builder

	take := func(pred func(rune) bool) {
		for !l.isEOF() && pred(l.peek()) {
			value.WriteRune(l.advance())
		}
	}

	isDateRune := func(r rune) bool { return isDigit(r) || r == '-' }
	isTimeRune := func(r rune) bool { return isDigit(r) || r == ':' || r == '.' }

	if l.peekAhead(2) != ':' {
		take(isDateRune)

		// Separator: 'T', 't', or a space followed by a time.
		sep := l.peek()
		if sep == 'T' || sep == 't' ||
			(sep == ' ' && isDigit(l.peekAhead(1)) && isDigit(l.peekAhead(2)) && l.peekAhead(3) == ':') {
			value.WriteRune(l.advance())
		} else {
			return Token{Kind: TokenDatetime, Value: value.String(), Line: line, Col: col}, nil
		}
	}

	take(isTimeRune)

	// Offset
	switch l.peek() {
	case 'Z', 'z':
		value.WriteRune(l.advance())
	case '+', '-':
		value.WriteRune(l.advance())
		take(isTimeRune)
	}

	return Token{Kind: TokenDatetime, Value: value.String(), Line: line, Col: col}, nil
}
