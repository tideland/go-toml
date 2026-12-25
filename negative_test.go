package toml

// Copyright (C) 2024 Frank Mueller / Tideland / Oldenburg / Germany
//
// All rights reserved. Use of this source code is governed
// by the new BSD license.

import (
	"errors"
	"strings"
	"testing"

	"tideland.dev/go/asserts/verify"
)

// TestParseInvalid tests that malformed input is rejected.
func TestParseInvalid(t *testing.T) {
	tests := map[string]string{
		"duplicate key":          "a=1\na=2",
		"key then table":         "a=1\n[a]\nb=1",
		"table reopened":         "[a]\nb=1\n[c]\n[a.b]\nx=1\n[a]\n",
		"table twice":            "[a]\n[a]",
		"value then table array": "a=1\n[[a]]",
		"table then table array": "[a]\n[[a]]",
		"dotted through value":   "a=1\na.b=2",
		"two pairs on a line":    "a=1 b=2",
		"trailing garbage":       "a=1 garbage",
		"trailing comma":         "a=1,",
		"array missing comma":    "a=[1 2]",
		"array double comma":     "a=[1,,2]",
		"unclosed array":         "a=[1,2",
		"inline missing comma":   "a={x=1 y=2}",
		"inline duplicate":       "a={x=1,x=2}",
		"unclosed inline":        "a={x=1",
		"empty table header":     "[]",
		"unclosed table header":  "[a",
		"table header garbage":   "[a] b=1",
		"missing value":          "a=",
		"missing key":            "=1",
		"bad escape":             `a="\q"`,
		"short unicode escape":   `a="\u00"`,
		"bad unicode scalar":     `a="\UFFFFFFFF"`,
		"surrogate escape":       `a="\uD800"`,
		"unclosed string":        `a="abc`,
		"unclosed multiline":     "a=\"\"\"abc",
		"newline in string":      "a=\"ab\ncd\"",
		"control char":           "a=\"\x01\"",
		"leading zero":           "a=01",
		"double underscore":      "a=1__0",
		"trailing underscore":    "a=1_",
		"empty hex":              "a=0x",
		"bad binary":             "a=0b102",
		"signed hex":             "a=+0xff",
		"int overflow":           "a=9223372036854775808",
		"bare sign":              "a=+",
		"float no fraction":      "a=1.",
		"float no integer":       "a=.5",
		"float empty exponent":   "a=1e",
		"bad datetime":           "a=1979-13-45",
		"bare word value":        "a=tru",
		"invalid utf8":           "a=\xff",
		"bad month":              "a=1979-13-01",
		"bad time":               "a=25:00:00",
		"date without day":       "a=1979-05",
		"offset without time":    "a=1979-05-27Z",
		"non-ascii bare key":     "é=1",
		"dotted redefines table": "a.b=1\n[a]",
		"header then dotted":     "[a.b]\n[a]\nb.c=1",
		"inline dotted conflict": "a={b={c=1},b.d=2}",
		"inline dotted dup":      "a={b.c=1,b.c=2}",
		"cr in comment":          "a=1 # x\ry\n",
		"bare cr":                "a=1\rb=2",
		"del in comment":         "a=1 # \x7f",
		"bad utf8 in comment":    "# \xff",
		"multiline key":          "\"\"\"key\"\"\" = 1",
		"multiline table key":    "['''tbl''']",
		"split table array open": "[ [t]]",
		"split table array end":  "[[t] ]",
		"single digit hour":      "a=2023-10-01T1:32:00Z",
		"offset minute 60":       "a=1985-06-18T17:04:07+12:60",
		"too many quotes":        `a="""x""""""`,
		"depth array":            "a=" + strings.Repeat("[", 101) + strings.Repeat("]", 101),
		"depth inline":           "a=" + strings.Repeat("{x=", 101) + "1" + strings.Repeat("}", 101),
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			doc, err := ParseString(input, "bad.toml")
			verify.Error(t, err)
			verify.True(t, doc == nil)
		})
	}
}

// TestParseValidEdgeCases tests inputs that are valid but easily mishandled.
func TestParseValidEdgeCases(t *testing.T) {
	doc, err := ParseString(`
unicode = "\u00e9\U0001F600"
crlf = """
line"""
pos_inf = +inf
neg_inf = -inf
under = 1_000
hex = 0xdead_beef
float = 6.626_070e-34
1234 = "digit key"
true = "bool key"
"quoted key" = 1
arr = [
  1,
  2, # comment
]
[a.b]
x = 1
[a]
y = 2
[[items]]
n = 1
[[items]]
n = 2
[items.sub]
z = 3
`, "edge.toml")
	verify.NoError(t, err)

	s, err := doc.GetString("unicode")
	verify.NoError(t, err)
	verify.Equal(t, s, "é😀")
	s, err = doc.GetString("crlf")
	verify.NoError(t, err)
	verify.Equal(t, s, "line")
	i, err := doc.GetInt("hex")
	verify.NoError(t, err)
	verify.Equal(t, i, int64(0xdeadbeef))
	i, err = doc.GetInt("under")
	verify.NoError(t, err)
	verify.Equal(t, i, int64(1000))
	s, err = doc.GetString("1234")
	verify.NoError(t, err)
	verify.Equal(t, s, "digit key")
	s, err = doc.GetString("true")
	verify.NoError(t, err)
	verify.Equal(t, s, "bool key")
	arr, err := doc.GetArray("arr")
	verify.NoError(t, err)
	verify.Length(t, arr, 2)
	i, err = doc.GetInt("a.b.x")
	verify.NoError(t, err)
	verify.Equal(t, i, int64(1))
	i, err = doc.GetInt("a.y")
	verify.NoError(t, err)
	verify.Equal(t, i, int64(2))

	// Sub table of a table array belongs to its last element.
	i, err = doc.GetInt("items.1.sub.z")
	verify.NoError(t, err)
	verify.Equal(t, i, int64(3))
	_, err = doc.GetInt("items.5.n")
	verify.Error(t, err)
}

// TestParseDuplicateKeysAllowed tests the config option.
func TestParseDuplicateKeysAllowed(t *testing.T) {
	cfg := NewConfig().SetAllowDuplicateKeys(true)
	doc, err := ParseStringWithConfig("a=1\na=2", "dup.toml", cfg)
	verify.NoError(t, err)
	i, err := doc.GetInt("a")
	verify.NoError(t, err)
	verify.Equal(t, i, int64(2))
}

// TestParseMaxDepth tests the configured depth limit.
func TestParseMaxDepth(t *testing.T) {
	input := "a=[[[1]]]"

	_, err := ParseStringWithConfig(input, "d.toml", NewConfig().SetMaxDepth(2))
	verify.Error(t, err)
	_, err = ParseStringWithConfig(input, "d.toml", NewConfig().SetMaxDepth(3))
	verify.NoError(t, err)
	_, err = ParseStringWithConfig("[a.b.c]", "d.toml", NewConfig().SetMaxDepth(2))
	verify.Error(t, err)

	// Extremely deep nesting must fail cleanly, not overflow the stack.
	deep := "a=" + strings.Repeat("[", 1_000_000)
	_, err = ParseString(deep, "deep.toml")
	verify.Error(t, err)
}

// TestParseWithConfigInvalid tests that an invalid config is rejected.
func TestParseWithConfigInvalid(t *testing.T) {
	cfg := NewConfig().SetMaxDepth(0)
	_, err := ParseStringWithConfig("a=1", "c.toml", cfg)
	verify.Error(t, err)
	_, err = ParseWithConfig("testdata/valid/basic.toml", cfg)
	verify.Error(t, err)
	_, err = Parse("testdata/does-not-exist.toml")
	verify.Error(t, err)
}

// FuzzParseString checks that parsing never panics or hangs, and that
// successful results can be traversed.
func FuzzParseString(f *testing.F) {
	seeds := []string{
		"", "a=1", "[a]\nb=\"c\"", "[[a]]\nb=1\n[[a]]", "a=[1,2,[3]]",
		"a={b=1,c={d=2}}", "a=\"\\u00e9\"", "a=1979-05-27T07:32:00Z",
		"a='''\nx'''", "a=0xff\nb=+inf\nc=1e10", "a.b.c=1", "# comment",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		doc, err := ParseString(input, "fuzz.toml")
		if err != nil {
			if doc != nil {
				t.Fatal("document returned together with error")
			}
			return
		}
		for _, k := range doc.Keys() {
			// Empty keys and keys containing dots are not addressable by path.
			if k == "" || strings.Contains(k, ".") {
				continue
			}
			if !doc.Has(k) {
				t.Fatalf("key %q listed but not found", k)
			}
		}
		for _, s := range doc.Sections() {
			if _, err := doc.Section(s); err != nil {
				t.Fatalf("section %q listed but not found", s)
			}
		}
	})
}

// FuzzLexer checks that the lexer terminates and never panics.
func FuzzLexer(f *testing.F) {
	for _, s := range []string{"a=1", "\"\\u", "'''", "+inf", "1979-", "0x", "#"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		l := NewLexer(input)
		for i := 0; i <= len(input)+1; i++ {
			tok, err := l.NextToken()
			if err != nil || tok.Kind == TokenEOF {
				return
			}
		}
		t.Fatal("lexer did not terminate")
	})
}

// TestDatetimeKinds tests the four datetime flavors.
func TestDatetimeKinds(t *testing.T) {
	doc, err := ParseString(`
odt = 1979-05-27T07:32:00-07:00
odt_space = 1979-05-27 07:32:00Z
odt_lower = 1979-05-27t07:32:00.5z
ldt = 1979-05-27T07:32:00
ld = 1979-05-27
lt = 07:32:00.123
list = [1979-05-27, 07:32:00]
`, "dt.toml")
	verify.NoError(t, err)

	want := map[string]DatetimeKind{
		"odt": OffsetDatetime, "odt_space": OffsetDatetime, "odt_lower": OffsetDatetime,
		"ldt": LocalDatetime, "ld": LocalDate, "lt": LocalTime,
	}
	for key, kind := range want {
		v, err := doc.Lookup(key)
		verify.NoError(t, err)
		verify.Equal(t, v.Kind(), KindDatetime)
		verify.Equal(t, v.DatetimeKind(), kind)
	}

	tm, err := doc.GetTime("odt_space")
	verify.NoError(t, err)
	verify.Equal(t, tm.Year(), 1979)
	verify.Equal(t, tm.Hour(), 7)

	v, err := doc.Lookup("list", "1")
	verify.NoError(t, err)
	verify.Equal(t, v.DatetimeKind(), LocalTime)
}

// TestLookup tests addressing keys that dot-notation cannot reach.
func TestLookup(t *testing.T) {
	doc, err := ParseString(`
"a.b" = 1
"" = 2
[sec]
"x.y" = 3
point = {x = 4, nested = {z = [5, {k = 6}]}}
`, "l.toml")
	verify.NoError(t, err)

	v, err := doc.Lookup("a.b")
	verify.NoError(t, err)
	verify.Equal(t, mustInt(t, v), int64(1))
	verify.True(t, doc.HasKeys(""))
	verify.True(t, doc.HasKeys("sec", "x.y"))
	verify.False(t, doc.HasKeys("a", "b"))
	verify.False(t, doc.HasKeys())

	// Inline tables and arrays are addressable by path.
	i, err := doc.GetInt("sec.point.nested.z.1.k")
	verify.NoError(t, err)
	verify.Equal(t, i, int64(6))
	_, err = doc.GetInt("sec.point.nested.z.9")
	verify.Error(t, err)
	_, err = doc.GetInt("sec.point.x.y")
	verify.Error(t, err)
}

// TestInlineTableDottedKeys tests dotted keys in inline tables.
func TestInlineTableDottedKeys(t *testing.T) {
	doc, err := ParseString("a = {b.c = 1, b.d = 2, e = 3}", "i.toml")
	verify.NoError(t, err)
	i, err := doc.GetInt("a.b.d")
	verify.NoError(t, err)
	verify.Equal(t, i, int64(2))
}

// TestStrictMode tests the additional restrictions of strict mode.
func TestStrictMode(t *testing.T) {
	strict := NewConfig().SetStrict(true)

	_, err := ParseString("a={x=1,}", "s.toml")
	verify.NoError(t, err)
	_, err = ParseStringWithConfig("a={x=1,}", "s.toml", strict)
	verify.Error(t, err)

	// Strict mode wins over AllowDuplicateKeys.
	_, err = ParseStringWithConfig("a=1\na=2", "s.toml", NewConfig().SetStrict(true).SetAllowDuplicateKeys(true))
	verify.Error(t, err)
}

// TestErrorPaths tests that lexer errors carry the file path and
// table array elements carry their name.
func TestErrorPaths(t *testing.T) {
	_, err := ParseString("a=\"\\q\"", "lex.toml")
	verify.Error(t, err)
	verify.True(t, strings.Contains(err.Error(), "lex.toml"))

	doc, err := ParseString("[x]\n[[x.items]]\n", "t.toml")
	verify.NoError(t, err)
	sec, err := doc.Section("x")
	verify.NoError(t, err)
	arr, err := sec.TableArray("items")
	verify.NoError(t, err)
	verify.Equal(t, arr[0].Name(), "items")
	verify.Equal(t, strings.Join(arr[0].FullPath(), "."), "x.items")
}

// TestParseKeyAndStringForms tests keys that look like values and
// multi-line string corner cases.
func TestParseKeyAndStringForms(t *testing.T) {
	doc, err := ParseString("-key = 1\n1.2 = 2\n2001-02-03 = 3\n10e3 = 4\ninf = 5\n"+
		"[-sect]\nx = 6\n[x.1.2]\ny = 7\n"+
		"[strs]\nq = \"\"\"\"one\" and two\"\"\"\"\ntrim = \"\"\"a\\  \n   b\"\"\"\nlit = ''''x''''\n", "k.toml")
	verify.NoError(t, err)

	i, err := doc.Lookup("-key")
	verify.NoError(t, err)
	verify.Equal(t, mustInt(t, i), int64(1))
	i, err = doc.Lookup("1", "2")
	verify.NoError(t, err)
	verify.Equal(t, mustInt(t, i), int64(2))
	for key, want := range map[string]int64{"2001-02-03": 3, "10e3": 4, "inf": 5} {
		i, err = doc.Lookup(key)
		verify.NoError(t, err)
		verify.Equal(t, mustInt(t, i), want)
	}
	n, err := doc.GetInt("-sect.x")
	verify.NoError(t, err)
	verify.Equal(t, n, int64(6))
	n, err = doc.GetInt("x.1.2.y")
	verify.NoError(t, err)
	verify.Equal(t, n, int64(7))

	str, err := doc.GetString("strs.q")
	verify.NoError(t, err)
	verify.Equal(t, str, `"one" and two"`)
	str, err = doc.GetString("strs.trim")
	verify.NoError(t, err)
	verify.Equal(t, str, "ab")
	str, err = doc.GetString("strs.lit")
	verify.NoError(t, err)
	verify.Equal(t, str, "'x'")
}

// TestDuplicateErrorCode tests that duplicate definitions report ErrDuplicate.
func TestDuplicateErrorCode(t *testing.T) {
	for _, input := range []string{"a=1\na=2", "[a]\n[a]", "a=1\n[a]", "a={x=1,x=2}", "a.b=1\n[a]"} {
		_, err := ParseString(input, "d.toml")
		var perr *ParseError
		verify.True(t, errors.As(err, &perr))
		verify.Equal(t, perr.Code, ErrDuplicate)
		verify.True(t, perr.Line > 0)
	}

	_, err := ParseString("a=", "d.toml")
	var perr *ParseError
	verify.True(t, errors.As(err, &perr))
	verify.Equal(t, perr.Code, ErrSyntax)
}
