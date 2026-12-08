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
TRIDENT_VERSION_OLD = 0.0.1
TRIDENT_VERSION = 0.1.0
`[1:]
		haveRta, haveTrident, err := findDeclarations(give)
		must.NoError(t, err)
		must.EqOp(t, RtaVersion("RTA_VERSION = 1.2.3"), haveRta)
		must.EqOp(t, TridentVersion("TRIDENT_VERSION = 0.1.0"), haveTrident)
	})

	t.Run("returns error for variables without declaration", func(t *testing.T) {
		t.Parallel()
		give := `
RTA_VERSION = 1.2.3
OTHER = ok
`[1:]
		_, _, err := findDeclarations(give)
		must.Error(t, err)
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
		haveRta, haveTrident, err := findDeclarations(give)
		must.NoError(t, err)
		must.EqOp(t, RtaVersion("RTA_VERSION = 1.2.3  # first declaration"), haveRta)
		must.EqOp(t, TridentVersion("TRIDENT_VERSION = 0.1.0"), haveTrident)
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
		haveRta, haveTrident, err := readCanonicalDeclarations(mainMakefilePath)
		must.NoError(t, err)
		must.EqOp(t, RtaVersion("RTA_VERSION = 1.2.3"), haveRta)
		must.EqOp(t, TridentVersion("TRIDENT_VERSION = 0.2.1"), haveTrident)
	})

	t.Run("Makefile does not exist", func(t *testing.T) {
		t.Parallel()
		mainMakefilePath := filepath.Join(t.TempDir(), "Makefile")
		haveRta, haveTrident, err := readCanonicalDeclarations(mainMakefilePath)
		must.ErrorIs(t, err, os.ErrNotExist)
		must.EqOp(t, RtaVersion(""), haveRta)
		must.EqOp(t, TridentVersion(""), haveTrident)
	})
}

func TestReplaceDeclarations(t *testing.T) {
	t.Parallel()

	rtaDeclaration := RtaVersion("RTA_VERSION = 1.2.3")
	tridentDeclaration := TridentVersion("TRIDENT_VERSION = 0.2.1")

	t.Run("does not add missing declarations", func(t *testing.T) {
		t.Parallel()
		give := `
RTA_VERSION = 9.9.9
TAIL=x
`[1:]
		have, modified := replaceDeclarations(give, rtaDeclaration, tridentDeclaration)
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
		have, modified := replaceDeclarations(give, rtaDeclaration, tridentDeclaration)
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
		have, modified := replaceDeclarations(give, rtaDeclaration, tridentDeclaration)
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
		have, modified := replaceDeclarations(give, rtaDeclaration, tridentDeclaration)
		must.False(t, modified)
		must.EqOp(t, give, have)
	})
}
