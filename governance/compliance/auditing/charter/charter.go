// Package charter reads the terms a project sets for its own audits from .strictly.yaml.
package charter

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/djurnel/strictly/governance/axioms/calisthenics/collections"
	"github.com/djurnel/strictly/governance/compliance/auditing/catalog"
	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

// FileName is the configuration file looked up at the root of the Git repository,
// or next to the audit target when there is no repository.
const FileName = ".strictly.yaml"

// Charter holds the terms of an audit: which axioms apply and how strictly.
// The zero Charter is the built-in default.
type Charter struct {
	disabled  exemptions
	level     string
	dedicated roster
}

// roster lists the structs with auxiliary fields a project declares as First-Class Collections.
type roster []artifact.Identity

func (r roster) copy() []artifact.Identity {
	return slices.Clone(r)
}

// custody establishes the terms of first-class-collections with this roster entrusted.
func (r roster) custody(level string) (collections.Custody, error) {
	return collections.Establish(level, r)
}

// exemptions is the set of axioms a project switched off.
type exemptions map[string]bool

func (e exemptions) exempt(axiom string) {
	e[axiom] = true
}

// Enables reports whether the project keeps an axiom enabled.
func (c *Charter) Enables(axiom string) bool {
	return !c.disabled[axiom]
}

// CollectionLevel returns the configured level of first-class-collections; empty means default.
func (c *Charter) CollectionLevel() string {
	return c.level
}

// DedicatedTypes returns a copy of the structs with auxiliary fields declared as First-Class Collections.
func (c *Charter) DedicatedTypes() []artifact.Identity {
	return c.dedicated.copy()
}

// Custody establishes the terms of first-class-collections as the project configured them.
func (c *Charter) Custody() (collections.Custody, error) {
	return c.dedicated.custody(c.level)
}

// Discover reads the Charter that governs an audit target. Without a file, the defaults apply.
func Discover(target string) (Charter, error) {
	location, err := locate(target)
	if err != nil {
		return Charter{}, err
	}
	raw, err := os.ReadFile(location)
	if errors.Is(err, fs.ErrNotExist) {
		return Charter{}, nil
	}
	if err != nil {
		return Charter{}, err
	}
	terms, err := Parse(raw)
	if err != nil {
		return Charter{}, fmt.Errorf("%s: %w", location, err)
	}
	return terms, nil
}

type document struct {
	Axioms map[string]yaml.Node `yaml:"axioms"`
}

type axiomTerms struct {
	Enabled *bool `yaml:"enabled"`
}

type collectionTerms struct {
	Enabled   *bool       `yaml:"enabled"`
	Level     string      `yaml:"level"`
	Dedicated dedications `yaml:"dedicated"`
}

// dedicatedTypes reads the dedicated structs the project declares.
func (t collectionTerms) dedicatedTypes() ([]artifact.Identity, error) {
	return t.Dedicated.identities()
}

// dedications are the dedicated structs of a project, each written as <import path>.<TypeName>.
type dedications []string

// Parse validates the content of a configuration file. Unknown keys, axioms and levels are rejected
// instead of being replaced by defaults.
func Parse(raw []byte) (Charter, error) {
	var doc document
	if err := decodeStrictly(raw, &doc); err != nil {
		return Charter{}, err
	}
	terms, err := doc.charter()
	if err != nil {
		return Charter{}, err
	}
	return terms, nil
}

// charter turns the document into a Charter, reporting every invalid axiom entry at once.
func (d document) charter() (Charter, error) {
	terms := Charter{disabled: exemptions{}}
	problems := make([]error, 0, len(d.Axioms))
	for _, axiom := range slices.Sorted(maps.Keys(d.Axioms)) {
		problems = append(problems, terms.adopt(axiom, d.Axioms[axiom]))
	}
	return terms, errors.Join(problems...)
}

func (c *Charter) adopt(axiom string, node yaml.Node) error {
	if !catalog.Knows(axiom) {
		return fmt.Errorf("unknown axiom %q", axiom)
	}
	raw, err := yaml.Marshal(&node)
	if err != nil {
		return err
	}
	enabled, err := c.adoptTerms(axiom, raw)
	if err != nil {
		return fmt.Errorf("axiom %s: %w", axiom, err)
	}
	if enabled != nil && !*enabled {
		c.disabled.exempt(axiom)
	}
	return nil
}

func (c *Charter) adoptTerms(axiom string, raw []byte) (*bool, error) {
	if axiom != collections.Axiom {
		var terms axiomTerms
		err := decodeStrictly(raw, &terms)
		return terms.Enabled, err
	}
	var terms collectionTerms
	if err := decodeStrictly(raw, &terms); err != nil {
		return nil, err
	}
	if _, err := collections.Establish(terms.Level, nil); err != nil {
		return nil, err
	}
	dedicated, err := terms.dedicatedTypes()
	c.level = terms.Level
	c.dedicated = dedicated
	return terms.Enabled, err
}

// identities reads every entry, and reports all the malformed ones together.
func (d dedications) identities() ([]artifact.Identity, error) {
	ids := make([]artifact.Identity, 0, len(d))
	problems := make([]error, 0, len(d))
	for _, entry := range d {
		id, err := identityOf(entry)
		ids = append(ids, id)
		problems = append(problems, err)
	}
	if err := errors.Join(problems...); err != nil {
		return nil, err
	}
	return ids, nil
}

// identityOf splits "<import path>.<TypeName>" at the dot that follows the last path segment.
func identityOf(entry string) (artifact.Identity, error) {
	segment := strings.LastIndex(entry, "/") + 1
	dot := strings.LastIndex(entry[segment:], ".")
	if dot <= 0 || segment+dot == len(entry)-1 {
		return artifact.Identity{}, fmt.Errorf("dedicated type %q must be written as <import path>.<TypeName>", entry)
	}
	return artifact.Identity{Package: entry[:segment+dot], Name: entry[segment+dot+1:]}, nil
}

func decodeStrictly(raw []byte, into any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	err := decoder.Decode(into)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

// locate finds where the configuration file of a target would be.
func locate(target string) (string, error) {
	start, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	if info, statErr := os.Stat(start); statErr == nil && !info.IsDir() {
		start = filepath.Dir(start)
	}
	return filepath.Join(repositoryRoot(start), FileName), nil
}

// repositoryRoot walks up to the directory that holds .git; without one, the start directory stands.
func repositoryRoot(start string) string {
	root, found := enclosingRepository(start)
	if !found {
		return start
	}
	return root
}

func enclosingRepository(dir string) (string, bool) {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		return dir, true
	}
	parent := filepath.Dir(dir)
	if parent == dir {
		return "", false
	}
	return enclosingRepository(parent)
}
