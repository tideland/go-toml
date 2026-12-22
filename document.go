package toml

// Copyright (C) 2024 Frank Mueller / Tideland / Oldenburg / Germany
//
// All rights reserved. Use of this source code is governed
// by the new BSD license.

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Section represents a TOML table (section).
type Section struct {
	name     string
	path     []string
	keys     map[string]*Value
	sections map[string]*Section
	arrays   map[string][]*Section
	parent   *Section
	defined  bool
	dotted   bool
}

// newSection creates a new Section with the given name and parent.
func newSection(name string, parent *Section) *Section {
	s := &Section{
		name:     name,
		keys:     make(map[string]*Value),
		sections: make(map[string]*Section),
		arrays:   make(map[string][]*Section),
		parent:   parent,
	}
	if parent != nil {
		s.path = append(append([]string{}, parent.path...), name)
	} else {
		if name != "" {
			s.path = []string{name}
		} else {
			s.path = []string{}
		}
	}
	return s
}

// Name returns the section name.
func (s *Section) Name() string {
	return s.name
}

// FullPath returns the full path of the section as a slice of strings.
func (s *Section) FullPath() []string {
	return append([]string{}, s.path...)
}

// Parent returns the parent section, or nil if this is the root.
func (s *Section) Parent() *Section {
	return s.parent
}

// Has checks if a key exists in this section.
func (s *Section) Has(key string) bool {
	_, ok := s.keys[key]
	return ok
}

// Keys returns all keys in this section (sorted).
func (s *Section) Keys() []string {
	keys := make([]string, 0, len(s.keys))
	for k := range s.keys {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Sections returns all subsection names (sorted).
func (s *Section) Sections() []string {
	names := make([]string, 0, len(s.sections))
	for n := range s.sections {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// TableArrays returns all table array names (sorted).
func (s *Section) TableArrays() []string {
	names := make([]string, 0, len(s.arrays))
	for n := range s.arrays {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Get retrieves a value by key.
func (s *Section) Get(key string) (*Value, error) {
	v, ok := s.keys[key]
	if !ok {
		return nil, NewErrorWithPath("get", key, fmt.Errorf("key not found"), ErrNotFound)
	}
	return v, nil
}

// Section returns a subsection by name.
func (s *Section) Section(name string) (*Section, error) {
	sec, ok := s.sections[name]
	if !ok {
		return nil, NewErrorWithPath("section", name, fmt.Errorf("section not found"), ErrNotFound)
	}
	return sec, nil
}

// TableArray returns an array of tables within this section.
func (s *Section) TableArray(name string) ([]*Section, error) {
	arr, ok := s.arrays[name]
	if !ok {
		return nil, NewErrorWithPath("table array", name, fmt.Errorf("table array not found"), ErrNotFound)
	}
	return arr, nil
}

// GetString retrieves a string value by key.
func (s *Section) GetString(key string) (string, error) {
	v, ok := s.keys[key]
	if !ok {
		return "", NewErrorWithPath("get", key, fmt.Errorf("key not found"), ErrNotFound)
	}
	return v.String()
}

// GetInt retrieves an integer value by key.
func (s *Section) GetInt(key string) (int64, error) {
	v, ok := s.keys[key]
	if !ok {
		return 0, NewErrorWithPath("get", key, fmt.Errorf("key not found"), ErrNotFound)
	}
	return v.Int()
}

// GetFloat retrieves a float value by key.
func (s *Section) GetFloat(key string) (float64, error) {
	v, ok := s.keys[key]
	if !ok {
		return 0, NewErrorWithPath("get", key, fmt.Errorf("key not found"), ErrNotFound)
	}
	return v.Float()
}

// GetBool retrieves a boolean value by key.
func (s *Section) GetBool(key string) (bool, error) {
	v, ok := s.keys[key]
	if !ok {
		return false, NewErrorWithPath("get", key, fmt.Errorf("key not found"), ErrNotFound)
	}
	return v.Bool()
}

// GetTime retrieves a datetime value by key.
func (s *Section) GetTime(key string) (time.Time, error) {
	v, ok := s.keys[key]
	if !ok {
		return time.Time{}, NewErrorWithPath("get", key, fmt.Errorf("key not found"), ErrNotFound)
	}
	return v.Time()
}

// GetArray retrieves an array value by key.
func (s *Section) GetArray(key string) ([]*Value, error) {
	v, ok := s.keys[key]
	if !ok {
		return nil, NewErrorWithPath("get", key, fmt.Errorf("key not found"), ErrNotFound)
	}
	return v.Array()
}

// setValue sets a value for a key in this section. A key already used
// by a value, table, or table array is an error unless overwriting
// values is allowed.
func (s *Section) setValue(key string, value *Value, overwrite bool) error {
	_, isValue := s.keys[key]
	_, isSection := s.sections[key]
	_, isArray := s.arrays[key]
	if isSection || isArray || (isValue && !overwrite) {
		return NewErrorWithPath("set", key, fmt.Errorf("key %q already defined", key), ErrDuplicate)
	}
	s.keys[key] = value
	return nil
}

// child returns the subsection with the given name for navigation. If
// the name is a table array the last element is returned, a value with
// that name is an error. Missing sections are created.
func (s *Section) child(name string) (*Section, error) {
	if sec, ok := s.sections[name]; ok {
		return sec, nil
	}
	if arr, ok := s.arrays[name]; ok {
		return arr[len(arr)-1], nil
	}
	if _, ok := s.keys[name]; ok {
		return nil, NewErrorWithPath("set", name, fmt.Errorf("key %q already defined as value", name), ErrDuplicate)
	}
	sec := newSection(name, s)
	s.sections[name] = sec
	return sec, nil
}

// addTableArrayElement adds an element to a table array.
func (s *Section) addTableArrayElement(name string) (*Section, error) {
	_, isValue := s.keys[name]
	_, isSection := s.sections[name]
	if isValue || isSection {
		return nil, NewErrorWithPath("set", name, fmt.Errorf("key %q already defined", name), ErrDuplicate)
	}
	sec := newSection(name, s)
	sec.defined = true
	s.arrays[name] = append(s.arrays[name], sec)
	return sec, nil
}

// Document represents a parsed TOML document.
type Document struct {
	root     *Section
	filepath string
}

// newDocument creates a new Document.
func newDocument(filepath string) *Document {
	return &Document{
		root:     newSection("", nil),
		filepath: filepath,
	}
}

// Root returns the root section of the document.
func (d *Document) Root() *Section {
	return d.root
}

// Path returns the source file path.
func (d *Document) Path() string {
	return d.filepath
}

// Has checks if a path exists in the document.
func (d *Document) Has(path string) bool {
	_, err := d.resolvePath(path)
	return err == nil
}

// Keys returns all top-level keys (sorted).
func (d *Document) Keys() []string {
	return d.root.Keys()
}

// Sections returns all top-level section names (sorted).
func (d *Document) Sections() []string {
	return d.root.Sections()
}

// Section returns a top-level section by name.
func (d *Document) Section(name string) (*Section, error) {
	return d.root.Section(name)
}

// TableArray returns a top-level table array.
func (d *Document) TableArray(name string) ([]*Section, error) {
	return d.root.TableArray(name)
}

// GetString retrieves a string value by dot-notation path.
func (d *Document) GetString(path string) (string, error) {
	v, err := d.resolvePath(path)
	if err != nil {
		return "", err
	}
	return v.String()
}

// GetInt retrieves an integer value by dot-notation path.
func (d *Document) GetInt(path string) (int64, error) {
	v, err := d.resolvePath(path)
	if err != nil {
		return 0, err
	}
	return v.Int()
}

// GetFloat retrieves a float value by dot-notation path.
func (d *Document) GetFloat(path string) (float64, error) {
	v, err := d.resolvePath(path)
	if err != nil {
		return 0, err
	}
	return v.Float()
}

// GetBool retrieves a boolean value by dot-notation path.
func (d *Document) GetBool(path string) (bool, error) {
	v, err := d.resolvePath(path)
	if err != nil {
		return false, err
	}
	return v.Bool()
}

// GetTime retrieves a datetime value by dot-notation path.
func (d *Document) GetTime(path string) (time.Time, error) {
	v, err := d.resolvePath(path)
	if err != nil {
		return time.Time{}, err
	}
	return v.Time()
}

// GetArray retrieves an array value by dot-notation path.
func (d *Document) GetArray(path string) ([]*Value, error) {
	v, err := d.resolvePath(path)
	if err != nil {
		return nil, err
	}
	return v.Array()
}

// Lookup retrieves a value by explicit key parts. In contrast to the
// dot-notation getters it can address keys containing dots or empty keys.
// Parts may name sections, table arrays followed by an element index,
// inline tables, and arrays followed by an index.
func (d *Document) Lookup(parts ...string) (*Value, error) {
	return d.resolveParts(strings.Join(parts, "."), parts)
}

// HasKeys checks if the key parts exist in the document.
func (d *Document) HasKeys(parts ...string) bool {
	_, err := d.Lookup(parts...)
	return err == nil
}

// resolvePath resolves a dot-notation path to a Value.
// Supports paths like "database.connection.timeout" and array indices like "fruits.0.name".
func (d *Document) resolvePath(path string) (*Value, error) {
	if path == "" {
		return nil, NewErrorWithPath("resolve", path, fmt.Errorf("empty path"), ErrInvalidPath)
	}
	return d.resolveParts(path, strings.Split(path, "."))
}

// resolveParts resolves key parts to a Value. The path is only used
// for error messages.
func (d *Document) resolveParts(path string, parts []string) (*Value, error) {
	if len(parts) == 0 {
		return nil, NewErrorWithPath("resolve", path, fmt.Errorf("empty path"), ErrInvalidPath)
	}

	current := d.root

	for i := 0; i < len(parts); i++ {
		part := parts[i]
		last := i == len(parts)-1

		if last {
			if v, ok := current.keys[part]; ok {
				return v, nil
			}
			return nil, NewErrorWithPath("resolve", path,
				fmt.Errorf("key not found: %s", part), ErrNotFound)
		}

		if sec, ok := current.sections[part]; ok {
			current = sec
			continue
		}

		// Table array followed by its element index
		if arr, ok := current.arrays[part]; ok {
			idx, err := strconv.Atoi(parts[i+1])
			if err != nil || idx < 0 || idx >= len(arr) || i+1 == len(parts)-1 {
				return nil, NewErrorWithPath("resolve", path,
					fmt.Errorf("invalid table array index: %s", parts[i+1]), ErrInvalidPath)
			}
			current = arr[idx]
			i++
			continue
		}

		// Inline table or array value followed by the remaining parts
		if v, ok := current.keys[part]; ok {
			return walkValue(path, v, parts[i+1:])
		}

		return nil, NewErrorWithPath("resolve", path,
			fmt.Errorf("section not found: %s", part), ErrNotFound)
	}

	return nil, NewErrorWithPath("resolve", path, fmt.Errorf("key not found"), ErrNotFound)
}

// walkValue descends into inline tables and arrays.
func walkValue(path string, v *Value, parts []string) (*Value, error) {
	for _, part := range parts {
		switch v.kind {
		case KindTable:
			next, ok := v.raw.(map[string]*Value)[part]
			if !ok {
				return nil, NewErrorWithPath("resolve", path,
					fmt.Errorf("key not found: %s", part), ErrNotFound)
			}
			v = next
		case KindArray:
			arr := v.raw.([]*Value)
			idx, err := strconv.Atoi(part)
			if err != nil || idx < 0 || idx >= len(arr) {
				return nil, NewErrorWithPath("resolve", path,
					fmt.Errorf("invalid array index: %s", part), ErrInvalidPath)
			}
			v = arr[idx]
		default:
			return nil, NewErrorWithPath("resolve", path,
				fmt.Errorf("cannot descend into %v at %s", v.kind, part), ErrInvalidPath)
		}
	}
	return v, nil
}
