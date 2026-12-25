// Tideland Go TOML - Examples
//
// Copyright (C) 2024-2026 Frank Mueller / Tideland / Oldenburg / Germany
//
// All rights reserved. Use of this source code is governed
// by the new BSD license.

package toml_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"tideland.dev/go/toml"
)

const exampleConfig = `
title = "Example"
debug = false

[server]
host = "localhost"
port = 8080
ratio = 0.75
started = 2024-05-01T10:30:00Z
tags = ["web", "api"]

[server.tls]
enabled = true

[database.primary]
dsn = "postgres://db1"

[[backends]]
name = "alpha"
weight = 3

[[backends]]
name = "beta"
weight = 7
`

// Example_flatAccess demonstrates reading values by dot-notation path.
func Example_flatAccess() {
	doc, err := toml.ParseString(exampleConfig, "example.toml")
	if err != nil {
		panic(err)
	}

	title, _ := doc.GetString("title")
	host, _ := doc.GetString("server.host")
	port, _ := doc.GetInt("server.port")
	ratio, _ := doc.GetFloat("server.ratio")
	tls, _ := doc.GetBool("server.tls.enabled")

	fmt.Println(title, host, port, ratio, tls)
	// Output: Example localhost 8080 0.75 true
}

// Example_sections demonstrates hierarchical navigation.
func Example_sections() {
	doc, err := toml.ParseString(exampleConfig, "example.toml")
	if err != nil {
		panic(err)
	}

	fmt.Println("top-level keys:", doc.Keys())
	fmt.Println("top-level sections:", doc.Sections())

	server, err := doc.Section("server")
	if err != nil {
		panic(err)
	}
	fmt.Println("server keys:", server.Keys())
	fmt.Println("server sections:", server.Sections())

	tls, _ := server.Section("tls")
	fmt.Println(tls.Name(), tls.FullPath(), tls.Parent().Name())

	port, _ := server.GetInt("port")
	fmt.Println("port:", port)
	// Output:
	// top-level keys: [debug title]
	// top-level sections: [database server]
	// server keys: [host port ratio started tags]
	// server sections: [tls]
	// tls [server tls] server
	// port: 8080
}

// Example_tableArrays demonstrates access to arrays of tables.
func Example_tableArrays() {
	doc, err := toml.ParseString(exampleConfig, "example.toml")
	if err != nil {
		panic(err)
	}

	backends, err := doc.TableArray("backends")
	if err != nil {
		panic(err)
	}
	for i, backend := range backends {
		name, _ := backend.GetString("name")
		weight, _ := backend.GetInt("weight")
		fmt.Printf("%d: %s (%d)\n", i, name, weight)
	}
	// Output:
	// 0: alpha (3)
	// 1: beta (7)
}

// Example_datetimeAndArrays demonstrates datetime and array values.
func Example_datetimeAndArrays() {
	doc, err := toml.ParseString(exampleConfig, "example.toml")
	if err != nil {
		panic(err)
	}

	started, _ := doc.GetTime("server.started")
	fmt.Println(started.UTC().Format("2006-01-02 15:04"))

	tags, _ := doc.GetArray("server.tags")
	for _, tag := range tags {
		name, _ := tag.String()
		fmt.Println(name)
	}
	// Output:
	// 2024-05-01 10:30
	// web
	// api
}

// Example_has demonstrates checking for the existence of values.
func Example_has() {
	doc, err := toml.ParseString(exampleConfig, "example.toml")
	if err != nil {
		panic(err)
	}

	fmt.Println(doc.Has("server.port"), doc.Has("server.missing"))

	server, _ := doc.Section("server")
	fmt.Println(server.Has("host"), server.Has("missing"))
	// Output:
	// true false
	// true false
}

// ExampleParse demonstrates parsing a file.
func ExampleParse() {
	dir, err := os.MkdirTemp("", "toml-example")
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			panic(err)
		}
	}()

	path := filepath.Join(dir, "app.toml")
	if err := os.WriteFile(path, []byte("[app]\nname = \"demo\"\n"), 0o600); err != nil {
		panic(err)
	}

	doc, err := toml.Parse(path)
	if err != nil {
		panic(err)
	}
	name, _ := doc.GetString("app.name")
	fmt.Println(name, doc.Path() == path)
	// Output: demo true
}

// ExampleParseString demonstrates parsing from memory.
func ExampleParseString() {
	doc, err := toml.ParseString("answer = 42\n", "inline")
	if err != nil {
		panic(err)
	}
	answer, _ := doc.GetInt("answer")
	fmt.Println(answer)
	// Output: 42
}

// ExampleParseWithConfig demonstrates how the configuration controls duplicate keys.
func ExampleParseWithConfig() {
	input := "a = 1\na = 2\n"

	_, err := toml.ParseStringWithConfig(input, "dup.toml", toml.NewConfig())
	var perr *toml.ParseError
	if errors.As(err, &perr) {
		fmt.Println(perr.Code)
	}

	cfg := toml.NewConfig().SetAllowDuplicateKeys(true)
	doc, err := toml.ParseStringWithConfig(input, "dup.toml", cfg)
	if err != nil {
		panic(err)
	}
	a, _ := doc.GetInt("a")
	fmt.Println(a)

	_, err = toml.ParseWithConfig("does-not-exist.toml", nil)
	if errors.As(err, &perr) {
		fmt.Println(perr.Code)
	}
	// Output:
	// duplicate
	// 2
	// io
}

// Example_tableArrayPaths demonstrates indexed paths into table arrays and
// Lookup for keys that dot paths cannot address.
func Example_tableArrayPaths() {
	doc, err := toml.ParseString(exampleConfig+"\n[dotted]\n\"a.b\" = 1\n", "example.toml")
	if err != nil {
		panic(err)
	}

	name, _ := doc.GetString("backends.1.name")
	fmt.Println(name)

	v, err := doc.Lookup("dotted", "a.b")
	if err != nil {
		panic(err)
	}
	n, _ := v.Int()
	fmt.Println(n)
	// Output:
	// beta
	// 1
}

// ExampleConfig demonstrates the configuration builder and its validation.
func ExampleConfig() {
	cfg := toml.NewConfig().
		SetStrict(true).
		SetAllowDuplicateKeys(true).
		SetMaxDepth(10)
	fmt.Println(cfg.Strict(), cfg.AllowDuplicateKeys(), cfg.MaxDepth(), cfg.Validate())

	bad := toml.NewConfig().SetMaxDepth(0)
	fmt.Println(bad.Validate())
	// Output:
	// true true 10 <nil>
	// max depth must be at least 1
}

// ExampleParseError demonstrates error inspection with errors.As.
func ExampleParseError() {
	_, err := toml.ParseString("key = \n", "broken.toml")

	var perr *toml.ParseError
	if errors.As(err, &perr) {
		fmt.Println(perr.Code, perr.Path, perr.Line > 0)
	}

	doc, _ := toml.ParseString("port = 80\n", "ok.toml")
	_, err = doc.GetString("port")
	if errors.As(err, &perr) {
		fmt.Println(perr.Code)
	}
	_, err = doc.GetInt("missing")
	if errors.As(err, &perr) {
		fmt.Println(perr.Code)
	}
	// Output:
	// syntax broken.toml true
	// type
	// not found
}

// ExampleValue demonstrates the typed value container.
func ExampleValue() {
	v := toml.NewIntegerValue(7)
	n, _ := v.Int()
	_, err := v.String()
	fmt.Println(v.Kind(), n, err != nil)
	// Output: integer 7 true
}

// ExampleLexer demonstrates the public tokenizer.
func ExampleLexer() {
	lexer := toml.NewLexer("a = 1\n")
	for {
		tok, err := lexer.NextToken()
		if err != nil {
			panic(err)
		}
		if tok.Kind == toml.TokenEOF {
			break
		}
		fmt.Println(tok.Kind)
	}
	// Output:
	// Key
	// Equals
	// Integer
	// Newline
}
