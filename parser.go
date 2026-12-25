package toml

// Copyright (C) 2024 Frank Mueller / Tideland / Oldenburg / Germany
//
// All rights reserved. Use of this source code is governed
// by the new BSD license.

import (
	"errors"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Parser parses TOML input into a Document.
type Parser struct {
	lexer   *Lexer
	current Token
	doc     *Document
	section *Section
	cfg     *Config
	depth   int
}

var (
	decimalIntRE = regexp.MustCompile(`^[+-]?(0|[1-9](_?[0-9])*)$`)
	hexIntRE     = regexp.MustCompile(`^0x[0-9a-fA-F](_?[0-9a-fA-F])*$`)
	octIntRE     = regexp.MustCompile(`^0o[0-7](_?[0-7])*$`)
	binIntRE     = regexp.MustCompile(`^0b[01](_?[01])*$`)
	datetimeRE   = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}(T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-](0\d|1\d|2[0-3]):[0-5]\d)?)?|\d{2}:\d{2}:\d{2}(\.\d+)?)$`)
	floatRE      = regexp.MustCompile(`^[+-]?(0|[1-9](_?[0-9])*)(\.[0-9](_?[0-9])*)?([eE][+-]?[0-9](_?[0-9])*)?$`)
)

// newParser creates a new parser for the given input.
func newParser(input string, filepath string, cfg *Config) *Parser {
	if cfg == nil {
		cfg = NewConfig()
	}
	p := &Parser{
		lexer: NewLexer(input),
		doc:   newDocument(filepath),
		cfg:   cfg,
	}
	p.section = p.doc.root
	return p
}

// Parse parses a TOML file from disk.
func Parse(filepath string) (*Document, error) {
	return ParseWithConfig(filepath, nil)
}

// ParseWithConfig parses a TOML file with custom configuration.
// A nil configuration uses the defaults.
func ParseWithConfig(filepath string, cfg *Config) (*Document, error) {
	if cfg != nil {
		if err := cfg.Validate(); err != nil {
			return nil, NewError("parse", err, ErrInvalid)
		}
	}
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, NewErrorWithPath("parse", filepath, err, ErrIO)
	}
	return ParseStringWithConfig(string(data), filepath, cfg)
}

// ParseString parses a TOML string.
func ParseString(input string, filepath string) (*Document, error) {
	return ParseStringWithConfig(input, filepath, nil)
}

// ParseStringWithConfig parses a TOML string with custom configuration.
// A nil configuration uses the defaults.
func ParseStringWithConfig(input string, filepath string, cfg *Config) (*Document, error) {
	if cfg != nil {
		if err := cfg.Validate(); err != nil {
			return nil, NewError("parse", err, ErrInvalid)
		}
	}
	if !utf8.ValidString(input) {
		return nil, NewErrorWithPath("parse", filepath, fmt.Errorf("invalid UTF-8 in input"), ErrSyntax)
	}
	p := newParser(input, filepath, cfg)
	if err := p.parse(); err != nil {
		return nil, err
	}
	return p.doc, nil
}

// parse is the main parsing loop.
func (p *Parser) parse() error {
	// Advance to first token
	if err := p.next(); err != nil {
		return err
	}

	for p.current.Kind != TokenEOF {
		// Skip newlines at top level
		if p.current.Kind == TokenNewline {
			if err := p.next(); err != nil {
				return err
			}
			continue
		}

		// Handle table headers [section] or [[array]]
		if p.current.Kind == TokenLeftBracket {
			if err := p.parseTable(); err != nil {
				return err
			}
			continue
		}

		// Handle key-value pairs
		if p.isKeyToken() {
			if err := p.parseKeyValue(); err != nil {
				return err
			}
			continue
		}

		return p.error(fmt.Errorf("unexpected token: %s", p.current.Kind))
	}

	return nil
}

// isKeyToken reports whether the current token can be used as a key part.
// Bare keys like "true", "1234", "1.2" or "2001-02-03" are lexed as values
// first, so such tokens are rescanned as bare keys.
func (p *Parser) isKeyToken() bool {
	switch p.current.Kind {
	case TokenKey:
		return true
	case TokenString:
		return !p.current.multiline
	case TokenBoolean, TokenInteger, TokenFloat, TokenDatetime:
		if tok, ok := p.lexer.rescanAsKey(p.current); ok {
			p.current = tok
			return true
		}
	}
	return false
}

// endOfLine requires the current token to end a statement.
func (p *Parser) endOfLine() error {
	switch p.current.Kind {
	case TokenNewline:
		return p.next()
	case TokenEOF:
		return nil
	}
	return p.error(fmt.Errorf("expected newline, got %s", p.current.Kind))
}

// enter increments the nesting depth and checks it against the limit.
func (p *Parser) enter() error {
	p.depth++
	if p.depth > p.cfg.maxDepth {
		return p.error(fmt.Errorf("maximum nesting depth %d exceeded", p.cfg.maxDepth))
	}
	return nil
}

// next advances to the next token.
func (p *Parser) next() error {
	tok, err := p.lexer.NextToken()
	if err != nil {
		var perr *ParseError
		if errors.As(err, &perr) && perr.Path == "" {
			perr.Path = p.doc.filepath
		}
		return err
	}
	p.current = tok
	return nil
}

// expect checks if the current token matches the expected kind and advances.
func (p *Parser) expect(kind TokenKind) error {
	if p.current.Kind != kind {
		return p.error(fmt.Errorf("expected %s, got %s", kind, p.current.Kind))
	}
	return p.next()
}

// error creates a parse error with current position.
func (p *Parser) error(err error) error {
	code := ErrSyntax
	var perr *ParseError
	if errors.As(err, &perr) && perr.Code != ErrInvalid {
		code = perr.Code
	}
	return NewErrorWithLocation("parse", p.doc.filepath,
		p.current.Line, p.current.Col, err, code)
}

// duplicateError creates a parse error for a duplicate definition.
func (p *Parser) duplicateError(err error) error {
	return NewErrorWithLocation("parse", p.doc.filepath,
		p.current.Line, p.current.Col, err, ErrDuplicate)
}

// parseTable parses a table header: [section] or [[array]].
func (p *Parser) parseTable() error {
	open := p.current
	if err := p.expect(TokenLeftBracket); err != nil {
		return err
	}

	// Check for array of tables [[...]]
	isArray := false
	if p.current.Kind == TokenLeftBracket {
		if p.current.Line != open.Line || p.current.Col != open.Col+1 {
			return p.error(fmt.Errorf("brackets of a table array header must be adjacent"))
		}
		isArray = true
		if err := p.next(); err != nil {
			return err
		}
	}

	// Parse table path
	path, err := p.parseTablePath()
	if err != nil {
		return err
	}

	// Expect closing bracket(s)
	closing := p.current
	if err := p.expect(TokenRightBracket); err != nil {
		return err
	}
	if isArray {
		if p.current.Line != closing.Line || p.current.Col != closing.Col+1 {
			return p.error(fmt.Errorf("brackets of a table array header must be adjacent"))
		}
		if err := p.expect(TokenRightBracket); err != nil {
			return err
		}
	}

	if err := p.endOfLine(); err != nil {
		return err
	}

	if len(path) > p.cfg.maxDepth {
		return p.error(fmt.Errorf("maximum nesting depth %d exceeded", p.cfg.maxDepth))
	}

	// Navigate to or create the section
	if isArray {
		sec, err := p.navigateToTableArray(path)
		if err != nil {
			return err
		}
		p.section = sec
	} else {
		sec, err := p.navigateToTable(path)
		if err != nil {
			return err
		}
		p.section = sec
	}

	return nil
}

// parseTablePath parses a dotted table path like "a.b.c".
func (p *Parser) parseTablePath() ([]string, error) {
	var path []string

	for {
		if !p.isKeyToken() {
			return nil, p.error(fmt.Errorf("expected key in table path"))
		}

		path = append(path, p.current.Value)
		if err := p.next(); err != nil {
			return nil, err
		}

		if p.current.Kind == TokenDot {
			if err := p.next(); err != nil {
				return nil, err
			}
			continue
		}

		break
	}

	return path, nil
}

// navigateToTable navigates to a table, creating it if necessary.
// Defining the same table explicitly twice is an error.
func (p *Parser) navigateToTable(path []string) (*Section, error) {
	current := p.doc.root

	for _, name := range path {
		next, err := current.child(name)
		if err != nil {
			return nil, p.error(err)
		}
		current = next
	}

	if current.defined || current.dotted {
		return nil, p.duplicateError(fmt.Errorf("table %q defined more than once", strings.Join(path, ".")))
	}
	current.defined = true

	return current, nil
}

// navigateToTableArray navigates to a table array, creating a new element.
func (p *Parser) navigateToTableArray(path []string) (*Section, error) {
	current := p.doc.root

	// Navigate to parent
	for i := 0; i < len(path)-1; i++ {
		next, err := current.child(path[i])
		if err != nil {
			return nil, p.error(err)
		}
		current = next
	}

	// Add array element
	sec, err := current.addTableArrayElement(path[len(path)-1])
	if err != nil {
		return nil, p.error(err)
	}
	return sec, nil
}

// parseKeyValue parses a key-value pair.
func (p *Parser) parseKeyValue() error {
	// Parse key (might be dotted)
	keys, err := p.parseKey()
	if err != nil {
		return err
	}

	// Expect equals
	if err := p.expect(TokenEquals); err != nil {
		return err
	}

	// Parse value
	value, err := p.parseValue()
	if err != nil {
		return err
	}

	// Navigate to the right section for dotted keys
	section := p.section
	for i := 0; i < len(keys)-1; i++ {
		next, err := section.child(keys[i])
		if err != nil {
			return p.error(err)
		}
		if next.defined {
			return p.duplicateError(fmt.Errorf("table %q already defined by a header", keys[i]))
		}
		next.dotted = true
		section = next
	}

	// Set the value
	finalKey := keys[len(keys)-1]
	if err := section.setValue(finalKey, value, p.cfg.allowDuplicateKeys && !p.cfg.strict); err != nil {
		return p.error(err)
	}

	return p.endOfLine()
}

// parseKey parses a key, which might be dotted like "a.b.c".
func (p *Parser) parseKey() ([]string, error) {
	var keys []string

	for {
		if !p.isKeyToken() {
			return nil, p.error(fmt.Errorf("expected key"))
		}

		keys = append(keys, p.current.Value)
		if err := p.next(); err != nil {
			return nil, err
		}

		if p.current.Kind == TokenDot {
			if err := p.next(); err != nil {
				return nil, err
			}
			continue
		}

		break
	}

	return keys, nil
}

// parseValue parses a value (string, integer, float, boolean, datetime, array, inline table).
func (p *Parser) parseValue() (*Value, error) {
	switch p.current.Kind {
	case TokenString:
		v := NewStringValue(p.current.Value)
		if err := p.next(); err != nil {
			return nil, err
		}
		return v, nil

	case TokenInteger:
		i, err := p.parseInteger(p.current.Value)
		if err != nil {
			return nil, p.error(err)
		}
		if err := p.next(); err != nil {
			return nil, err
		}
		return NewIntegerValue(i), nil

	case TokenFloat:
		f, err := p.parseFloat(p.current.Value)
		if err != nil {
			return nil, p.error(err)
		}
		if err := p.next(); err != nil {
			return nil, err
		}
		return NewFloatValue(f), nil

	case TokenBoolean:
		b := p.current.Value == "true"
		if err := p.next(); err != nil {
			return nil, err
		}
		return NewBooleanValue(b), nil

	case TokenDatetime:
		t, kind, err := p.parseDatetime(p.current.Value)
		if err != nil {
			return nil, p.error(err)
		}
		if err := p.next(); err != nil {
			return nil, err
		}
		return NewLocalDatetimeValue(t, kind), nil

	case TokenLeftBracket:
		if err := p.enter(); err != nil {
			return nil, err
		}
		defer func() { p.depth-- }()
		return p.parseArray()

	case TokenLeftBrace:
		if err := p.enter(); err != nil {
			return nil, err
		}
		defer func() { p.depth-- }()
		return p.parseInlineTable()

	default:
		return nil, p.error(fmt.Errorf("unexpected token for value: %s", p.current.Kind))
	}
}

// parseInteger parses an integer value (decimal, hex, octal, binary).
func (p *Parser) parseInteger(s string) (int64, error) {
	clean := strings.ReplaceAll(s, "_", "")

	switch {
	case hexIntRE.MatchString(s):
		return strconv.ParseInt(clean[2:], 16, 64)
	case octIntRE.MatchString(s):
		return strconv.ParseInt(clean[2:], 8, 64)
	case binIntRE.MatchString(s):
		return strconv.ParseInt(clean[2:], 2, 64)
	case decimalIntRE.MatchString(s):
		return strconv.ParseInt(clean, 10, 64)
	}

	return 0, fmt.Errorf("invalid integer: %q", s)
}

// parseFloat parses a float value.
func (p *Parser) parseFloat(s string) (float64, error) {
	// Handle special values
	switch s {
	case "inf", "+inf":
		return math.Inf(1), nil
	case "-inf":
		return math.Inf(-1), nil
	case "nan", "+nan", "-nan":
		return math.NaN(), nil
	}

	if !floatRE.MatchString(s) {
		return 0, fmt.Errorf("invalid float: %q", s)
	}

	return strconv.ParseFloat(strings.ReplaceAll(s, "_", ""), 64)
}

// parseDatetime parses a datetime value and reports its flavor.
func (p *Parser) parseDatetime(s string) (time.Time, DatetimeKind, error) {
	// The lexer allows a space or lowercase t as separator and lowercase z.
	norm := s
	if i := strings.IndexAny(norm, " t"); i >= 0 {
		norm = norm[:i] + "T" + norm[i+1:]
	}
	norm = strings.Replace(norm, "z", "Z", 1)

	if !datetimeRE.MatchString(norm) {
		return time.Time{}, 0, fmt.Errorf("invalid datetime format: %s", s)
	}

	formats := []struct {
		layout string
		kind   DatetimeKind
	}{
		{time.RFC3339Nano, OffsetDatetime},
		{"2006-01-02T15:04:05", LocalDatetime},
		{"2006-01-02", LocalDate},
		{"15:04:05", LocalTime},
	}

	for _, f := range formats {
		if t, err := time.Parse(f.layout, norm); err == nil {
			return t, f.kind, nil
		}
	}

	return time.Time{}, 0, fmt.Errorf("invalid datetime format: %s", s)
}

// parseArray parses an array value.
func (p *Parser) parseArray() (*Value, error) {
	if err := p.expect(TokenLeftBracket); err != nil {
		return nil, err
	}

	var elements []*Value

	for {
		for p.current.Kind == TokenNewline {
			if err := p.next(); err != nil {
				return nil, err
			}
		}
		if p.current.Kind == TokenRightBracket {
			break
		}

		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}

		elements = append(elements, val)

		for p.current.Kind == TokenNewline {
			if err := p.next(); err != nil {
				return nil, err
			}
		}

		if p.current.Kind == TokenComma {
			if err := p.next(); err != nil {
				return nil, err
			}
			continue
		}
		if p.current.Kind != TokenRightBracket {
			return nil, p.error(fmt.Errorf("expected comma or RightBracket, got %s", p.current.Kind))
		}
	}

	if err := p.expect(TokenRightBracket); err != nil {
		return nil, err
	}

	return NewArrayValue(elements), nil
}

// parseInlineTable parses an inline table.
func (p *Parser) parseInlineTable() (*Value, error) {
	if err := p.expect(TokenLeftBrace); err != nil {
		return nil, err
	}

	table := make(map[string]*Value)
	// Tables created by dotted keys may be extended by later keys.
	implicit := make(map[*Value]bool)
	trailingComma := false

	for p.current.Kind != TokenRightBrace {
		keys, err := p.parseKey()
		if err != nil {
			return nil, err
		}

		// Expect equals
		if err := p.expect(TokenEquals); err != nil {
			return nil, err
		}

		// Parse value
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}

		if err := insertDotted(table, implicit, keys, val); err != nil {
			return nil, p.duplicateError(err)
		}

		trailingComma = false
		if p.current.Kind == TokenComma {
			trailingComma = true
			if err := p.next(); err != nil {
				return nil, err
			}
			continue
		}
		if p.current.Kind != TokenRightBrace {
			return nil, p.error(fmt.Errorf("expected comma or RightBrace, got %s", p.current.Kind))
		}
	}

	if trailingComma && p.cfg.strict {
		return nil, p.error(fmt.Errorf("trailing comma in inline table not allowed in strict mode"))
	}

	if err := p.expect(TokenRightBrace); err != nil {
		return nil, err
	}

	return NewTableValue(table), nil
}

// insertDotted stores val below the dotted key path in table. Tables
// created on the way are marked as implicit and may be extended again.
func insertDotted(table map[string]*Value, implicit map[*Value]bool, keys []string, val *Value) error {
	for _, key := range keys[:len(keys)-1] {
		next, ok := table[key]
		if !ok {
			next = NewTableValue(make(map[string]*Value))
			implicit[next] = true
			table[key] = next
		} else if !implicit[next] {
			return fmt.Errorf("key %q already defined in inline table", key)
		}
		table = next.raw.(map[string]*Value)
	}

	last := keys[len(keys)-1]
	if _, dup := table[last]; dup {
		return fmt.Errorf("duplicate key %q in inline table", last)
	}
	table[last] = val
	return nil
}
