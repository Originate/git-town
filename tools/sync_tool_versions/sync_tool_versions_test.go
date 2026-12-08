package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/git-town/git-town/v24/pkg/asserts"
	"github.com/shoenig/test/must"
)

func TestFindDeclarations(t *testing.T) {
	t.Parallel()

	t.Run("ignores variables whose name starts with the name of a synced variable", func(t *testing.T) {
		t.Parallel()
		give := `
RTA_VERSION_OLD = 0.0.1
RTA_VERSION = 1.2.3
`[1:]
		have := findDeclarations(give, []VariableName{"RTA_VERSION"})
		want := map[VariableName]string{
			"RTA_VERSION": "RTA_VERSION = 1.2.3",
		}
		must.MapEq(t, want, have)
	})

	t.Run("omits variables without declaration", func(t *testing.T) {
		t.Parallel()
		give := `
RTA_VERSION = 1.2.3
OTHER = ok
`[1:]
		have := findDeclarations(give, []VariableName{"RTA_VERSION", "TRIDENT_VERSION"})
		want := map[VariableName]string{
			"RTA_VERSION": "RTA_VERSION = 1.2.3",
		}
		must.MapEq(t, want, have)
	})

	t.Run("returns the first declaration of each variable", func(t *testing.T) {
		t.Parallel()
		give := `
# header
RTA_VERSION = 1.2.3  # first declaration
TRIDENT_VERSION = 0.1.0
OTHER = ok
RTA_VERSION = 4.5.6  # second declaration
TRIDENT_VERSION = 0.2.0
`[1:]
		have := findDeclarations(give, []VariableName{"RTA_VERSION", "TRIDENT_VERSION"})
		want := map[VariableName]string{
			"RTA_VERSION":     "RTA_VERSION = 1.2.3  # first declaration",
			"TRIDENT_VERSION": "TRIDENT_VERSION = 0.1.0",
		}
		must.MapEq(t, want, have)
	})
}

func TestReadCanonicalDeclarations(t *testing.T) {
	t.Parallel()

	t.Run("all variables declared", func(t *testing.T) {
		t.Parallel()
		mainMakefilePath := filepath.Join(t.TempDir(), "Makefile")
		makefileContents := `
RTA_VERSION = 1.2.3
TRIDENT_VERSION = 0.2.1
`[1:]
		asserts.NoError(os.WriteFile(mainMakefilePath, []byte(makefileContents), 0o600))
		have, err := readCanonicalDeclarations(mainMakefilePath, []VariableName{"RTA_VERSION", "TRIDENT_VERSION"})
		must.NoError(t, err)
		want := map[VariableName]string{
			"RTA_VERSION":     "RTA_VERSION = 1.2.3",
			"TRIDENT_VERSION": "TRIDENT_VERSION = 0.2.1",
		}
		must.MapEq(t, want, have)
	})

	t.Run("some variables not declared", func(t *testing.T) {
		t.Parallel()
		mainMakefilePath := filepath.Join(t.TempDir(), "Makefile")
		makefileContents := `
TRIDENT_VERSION = 0.2.1
`[1:]
		asserts.NoError(os.WriteFile(mainMakefilePath, []byte(makefileContents), 0o600))
		have, err := readCanonicalDeclarations(mainMakefilePath, []VariableName{"RTA_VERSION", "TRIDENT_VERSION", "OTHER_VERSION"})
		must.EqError(t, err, mainMakefilePath+" does not declare these variables: RTA_VERSION, OTHER_VERSION")
		must.Nil(t, have)
	})

	t.Run("Makefile does not exist", func(t *testing.T) {
		t.Parallel()
		mainMakefilePath := filepath.Join(t.TempDir(), "Makefile")
		have, err := readCanonicalDeclarations(mainMakefilePath, []VariableName{"RTA_VERSION"})
		must.ErrorIs(t, err, os.ErrNotExist)
		must.Nil(t, have)
	})
}

func TestReplaceDeclarations(t *testing.T) {
	t.Parallel()

	canonicalLines := map[VariableName]string{
		"RTA_VERSION":     "RTA_VERSION = 1.2.3",
		"TRIDENT_VERSION": "TRIDENT_VERSION = 0.2.1",
	}

	t.Run("does not add missing declarations", func(t *testing.T) {
		t.Parallel()
		give := `
RTA_VERSION = 9.9.9
TAIL=x
`[1:]
		have, modified := replaceDeclarations(give, canonicalLines)
		want := `
RTA_VERSION = 1.2.3
TAIL=x
`[1:]
		must.True(t, modified)
		must.EqOp(t, want, have)
	})

	t.Run("replaces all declarations", func(t *testing.T) {
		t.Parallel()
		give := `
HEADER = ok
RTA_VERSION = 9.9.9
TRIDENT_VERSION = 0.0.1
TAIL=x
`[1:]
		have, modified := replaceDeclarations(give, canonicalLines)
		want := `
HEADER = ok
RTA_VERSION = 1.2.3
TRIDENT_VERSION = 0.2.1
TAIL=x
`[1:]
		must.True(t, modified)
		must.EqOp(t, want, have)
	})

	t.Run("replaces only outdated declarations", func(t *testing.T) {
		t.Parallel()
		give := `
RTA_VERSION = 1.2.3
TRIDENT_VERSION = 0.0.1
`[1:]
		have, modified := replaceDeclarations(give, canonicalLines)
		want := `
RTA_VERSION = 1.2.3
TRIDENT_VERSION = 0.2.1
`[1:]
		must.True(t, modified)
		must.EqOp(t, want, have)
	})

	t.Run("unchanged", func(t *testing.T) {
		t.Parallel()
		give := `
HEADER = ok
RTA_VERSION = 1.2.3
TRIDENT_VERSION = 0.2.1
TAIL=x
`[1:]
		have, modified := replaceDeclarations(give, canonicalLines)
		must.False(t, modified)
		must.EqOp(t, give, have)
	})
}
