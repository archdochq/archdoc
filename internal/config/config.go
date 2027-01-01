// Package config loads and validates archdoc.json.
package config

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ErrNotFound reports that no archdoc.json exists in the starting directory or
// any of its ancestors.
var ErrNotFound = errors.New("no archdoc.json found")

// Filename is the name of the configuration file, searched for by Find.
const Filename = "archdoc.json"

// JSONSchema is the published schema of archdoc.json, so an editor or a
// validator can check a file against exactly what this binary describes.
//
//go:embed schema.json
var JSONSchema []byte

// Defaults are exported so that init can scaffold a file holding them rather
// than keeping a second copy of the same numbers.

// Defaults for keys absent from archdoc.json. Name has no default and is
// required.
const (
	DefaultBranch       = "main"
	DefaultRoot         = "."
	DefaultStrict       = true
	DefaultRefStaleDays = 180
)

// Key is one key of archdoc.json, as the reference publishes it.
type Key struct {
	Name string
	// Type is the key's JSON type.
	Type     string
	Required bool
	// Default is what Load applies where the key is absent, nil for a
	// required key and for $schema, which has none.
	Default any
}

// Keys is every key of archdoc.json: $schema, which init does not write,
// then the rest in the order init writes them.
var Keys = []Key{
	{Name: "$schema", Type: "string"},
	{Name: "name", Type: "string", Required: true},
	{Name: "branch", Type: "string", Default: DefaultBranch},
	{Name: "root", Type: "string", Default: DefaultRoot},
	{Name: "strict", Type: "boolean", Default: DefaultStrict},
	{Name: "ref_stale_days", Type: "integer", Default: DefaultRefStaleDays},
	{Name: "acknowledged", Type: "object", Default: map[string][]string{}},
}

// Config is the contents of archdoc.json.
type Config struct {
	// Schema is the address of the schema the file says it is written
	// against. Nothing reads it: Load checks that it is a string and no more.
	//
	// Left out where empty, so init does not write it: a release before the
	// one reading it refuses the key.
	Schema string `json:"$schema,omitempty"`

	Name         string `json:"name"`
	Branch       string `json:"branch"`
	Root         string `json:"root"`
	Strict       bool   `json:"strict"`
	RefStaleDays int    `json:"ref_stale_days"`
	// Acknowledged names frozen documents, by path within root, and the rules
	// whose warnings on each are accepted. Which paths and codes these are is
	// not checked here, since this package knows neither: L22 reports both.
	//
	// Left out where empty, so init does not write it: a release before the
	// one reading it refuses the key, and a repository acknowledging nothing
	// must not fail under such a pin.
	Acknowledged map[string][]string `json:"acknowledged,omitempty"`

	// Path is the absolute location of the archdoc.json this was loaded from.
	// It is not part of the file, and naming it here keeps a document that
	// mentions "path" an unknown-field error rather than a way to set it.
	Path string `json:"-"`
}

// Dir is the directory holding archdoc.json. Root is relative to it.
func (c *Config) Dir() string { return filepath.Dir(c.Path) }

// RootDir is the absolute directory holding the document directories, and
// everything else archdoc generates. ValidateRoot, which Load applies, is what
// keeps it inside the repository.
func (c *Config) RootDir() string { return filepath.Join(c.Dir(), c.Root) }

// ValidateRoot reports whether root names a directory inside the repository.
//
// root exists so that a specification can live in a subdirectory of the project
// it documents, and nothing else: an unchecked "../victim" made archdoc write
// INDEX.md, and create a glossary, in a directory nobody named. The check is
// lexical, which is the same shape as the paths it guards.
func ValidateRoot(root string) error {
	if filepath.IsAbs(root) {
		return fmt.Errorf("root must be relative to the directory holding %s, got %q", Filename, root)
	}
	if clean := filepath.Clean(root); clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return fmt.Errorf("root must not lead outside the directory holding %s, got %q", Filename, root)
	}
	return nil
}

// rootStaysInside checks the resolved root, which ValidateRoot cannot: that
// test is lexical and a symlink is not. A root of "docs" pointing at a
// directory elsewhere passed the spelling check and then had INDEX.md and a
// glossary written into it.
//
// A root that does not exist yet is not an error, because `archdoc init`
// creates it.
func rootStaysInside(c *Config) error {
	root, err := filepath.EvalSymlinks(c.RootDir())
	if err != nil {
		return nil
	}
	base, err := filepath.EvalSymlinks(c.Dir())
	if err != nil {
		return nil
	}
	rel, err := filepath.Rel(base, root)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("root resolves to %s, which is outside the directory holding %s", root, Filename)
	}
	return nil
}

// Find walks up from dir looking for archdoc.json and loads the first one it
// finds. It returns ErrNotFound if it reaches the filesystem root first.
func Find(dir string) (*Config, error) {
	current, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	for {
		candidate := filepath.Join(current, Filename)
		switch _, err := os.Stat(candidate); {
		case err == nil:
			return Load(candidate)
		case !errors.Is(err, os.ErrNotExist):
			return nil, err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return nil, fmt.Errorf("%w in %s or any parent directory", ErrNotFound, dir)
		}
		current = parent
	}
}

// Load reads and validates the archdoc.json at path.
func Load(path string) (*Config, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}

	// Decoding on top of a struct already holding the defaults is what makes an
	// absent key differ from one written as the zero value: encoding/json only
	// assigns the fields the document actually mentions.
	c := &Config{
		Path:         abs,
		Branch:       DefaultBranch,
		Root:         DefaultRoot,
		Strict:       DefaultStrict,
		RefStaleDays: DefaultRefStaleDays,
		Acknowledged: map[string][]string{},
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	// Decode reads one value and leaves the rest of the stream, so a second
	// object or any trailing text was silently ignored. A second decode that
	// must reach EOF is the check; dec.More() is not, because it means "another
	// element of the current array or object" and reports false for a stray
	// brace.
	if err := dec.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: unexpected content after the closing brace", path)
	}
	// encoding/json matches a key to a field without regard to case, and reads
	// null as leaving the field alone, so {"NAME": "x"} loaded as name and
	// {"strict": null} as the default. The keys are checked as written.
	var written map[string]json.RawMessage
	if err := json.Unmarshal(data, &written); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, key := range slices.Sorted(maps.Keys(written)) {
		if !slices.ContainsFunc(Keys, func(k Key) bool { return k.Name == key }) {
			return nil, fmt.Errorf("%s: unknown key %q", path, key)
		}
		if bytes.Equal(written[key], []byte("null")) {
			return nil, fmt.Errorf("%s: %s must not be null", path, key)
		}
	}
	// A null in a list of rules decodes as an empty string, which is the same
	// leniency as null for a key, one level down.
	if raw, ok := written["acknowledged"]; ok {
		var rules map[string][]*string
		if err := json.Unmarshal(raw, &rules); err != nil {
			return nil, fmt.Errorf("%s: acknowledged: %w", path, err)
		}
		for _, doc := range slices.Sorted(maps.Keys(rules)) {
			if slices.Contains(rules[doc], nil) {
				return nil, fmt.Errorf("%s: acknowledged %s must not list null", path, doc)
			}
		}
	}

	if err := Validate(c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

// Validate is every check Load applies to a configuration, exported so that
// `archdoc init` can apply them to the settings it is about to write rather
// than discovering them when it reads the file back.
//
// It used to discover them there: init wrote the whole scaffold and then failed
// loading its own archdoc.json, leaving a dead configuration behind that made
// init refuse to run again and every other command fail. The checks it did
// mirror ran before the interactive prompts, so a root typed at the prompt was
// checked by nothing at all.
func Validate(c *Config) error {
	if c.Name == "" {
		return errors.New("name is required and must not be empty")
	}
	if !validBranch(c.Branch) {
		return fmt.Errorf("branch must be a valid git branch name, got %q", c.Branch)
	}
	if c.RefStaleDays < 0 {
		return fmt.Errorf("ref_stale_days must not be negative, got %d", c.RefStaleDays)
	}
	for _, doc := range slices.Sorted(maps.Keys(c.Acknowledged)) {
		rules := c.Acknowledged[doc]
		if len(rules) == 0 {
			return fmt.Errorf("acknowledged %s must list at least one rule", doc)
		}
		for i, rule := range rules {
			if slices.Contains(rules[:i], rule) {
				return fmt.Errorf("acknowledged %s lists %s twice", doc, rule)
			}
		}
	}
	if err := ValidateRoot(c.Root); err != nil {
		return err
	}
	return rootStaysInside(c)
}

// validBranch reports whether git would accept name as a branch, by the rules
// of git check-ref-format --branch. The branch reaches git by its full ref, so
// "@", which git reads as HEAD when bare, is a branch like any other. The
// branch is also rendered into the workflow, and the characters that break a
// YAML scalar there, a colon, a space and a line break, are all among those git
// refuses.
func validBranch(name string) bool {
	switch {
	case name == "", name == "HEAD",
		strings.HasPrefix(name, "-"), strings.HasPrefix(name, "/"),
		strings.HasSuffix(name, "/"), strings.HasSuffix(name, "."),
		strings.Contains(name, ".."), strings.Contains(name, "//"), strings.Contains(name, "@{"),
		strings.ContainsAny(name, " ~^:?*[\\"),
		strings.ContainsFunc(name, func(r rune) bool { return r < 0x20 || r == 0x7f }):
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".lock") {
			return false
		}
	}
	return true
}

// Settings is what L11 and the merge rules read from an archdoc.json as it
// stands on a branch: its root and strict. Its branch is not read: the base is
// found through the working tree's.
type Settings struct {
	Root   string
	Strict bool
}

// SettingsIn reads those settings from an archdoc.json's contents, as Load
// decides them for a file Load accepts, without validating anything else. It
// is for a configuration as it stands on a branch, which is never loaded from
// disk, and is lenient on purpose: a branch's archdoc.json written before a
// check Load now makes must not make the comparison fail.
func SettingsIn(data []byte) (Settings, error) {
	s := Settings{Root: DefaultRoot, Strict: DefaultStrict}
	if err := json.Unmarshal(data, &struct {
		Root   *string `json:"root"`
		Strict *bool   `json:"strict"`
	}{&s.Root, &s.Strict}); err != nil {
		return Settings{}, err
	}
	return s, nil
}
