package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/shoenig/test/must"
)

func TestFindDeclarations(t *testing.T) {
	t.Parallel()

	t.Run("finds declarations in the last line", func(t *testing.T) {
		t.Parallel()
		give := "RTA_VERSION = 1.2.3\nTRIDENT_VERSION = 0.1.0"
		haveRta, haveTrident := findDeclarations(give)
		must.EqOp(t, RtaLine("RTA_VERSION = 1.2.3"), haveRta)
		must.EqOp(t, TridentLine("TRIDENT_VERSION = 0.1.0"), haveTrident)
	})

	t.Run("panics if no RTA_VERSION is found", func(t *testing.T) {
		t.Parallel()
		give := `
TRIDENT_VERSION = 0.1.0
OTHER = ok
`[1:]
		defer func() {
			panicValue := recover()
			panicErr, isErr := panicValue.(error)
			must.True(t, isErr)
			must.StrContains(t, panicErr.Error(), "no RTA_VERSION declaration found")
		}()
		findDeclarations(give)
		t.Fatal("should have panicked")
	})

	t.Run("panics if no TRIDENT_VERSION is found", func(t *testing.T) {
		t.Parallel()
		give := `
RTA_VERSION = 1.2.3
OTHER = ok
`[1:]
		defer func() {
			panicValue := recover()
			panicErr, isErr := panicValue.(error)
			must.True(t, isErr)
			must.StrContains(t, panicErr.Error(), "no TRIDENT_VERSION declaration found")
		}()
		findDeclarations(give)
		t.Fatal("should have panicked")
	})

	t.Run("requires full variable name match", func(t *testing.T) {
		t.Parallel()
		give := `
RTA_VERSION_OTHER = 0.0.1
RTA_VERSION = 1.2.3
TRIDENT_VERSION_OTHER = 0.0.1
TRIDENT_VERSION = 0.1.0
`[1:]
		haveRta, haveTrident := findDeclarations(give)
		must.EqOp(t, RtaLine("RTA_VERSION = 1.2.3"), haveRta)
		must.EqOp(t, TridentLine("TRIDENT_VERSION = 0.1.0"), haveTrident)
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
		haveRta, haveTrident := findDeclarations(give)
		must.EqOp(t, RtaLine("RTA_VERSION = 1.2.3  # first declaration"), haveRta)
		must.EqOp(t, TridentLine("TRIDENT_VERSION = 0.1.0"), haveTrident)
	})
}

func TestMakefilesToUpdate(t *testing.T) {
	t.Parallel()

	t.Run("directory does not exist", func(t *testing.T) {
		t.Parallel()
		fsys := os.DirFS(filepath.Join(t.TempDir(), "missing"))
		defer func() {
			panicValue := recover()
			panicErr, isErr := panicValue.(error)
			must.True(t, isErr)
			must.ErrorIs(t, panicErr, fs.ErrNotExist)
		}()
		for range makefilesToUpdate(fsys) {
			t.Fatal("should not emit any paths")
		}
		t.Fatal("should have panicked")
	})

	t.Run("emits all Makefiles except the root one and those in skipped directories", func(t *testing.T) {
		t.Parallel()
		fsys := fstest.MapFS{
			".git/Makefile":                 {},
			"alpha/beta/Makefile":           {},
			"alpha/Makefile":                {},
			"alpha/other.txt":               {},
			"gamma/Makefile.old":            {},
			"Makefile":                      {},
			"node_modules/package/Makefile": {},
			"vendor/Makefile":               {},
		}
		have := slices.Collect(makefilesToUpdate(fsys))
		want := []string{"alpha/Makefile", "alpha/beta/Makefile"}
		must.Eq(t, want, have)
	})

	t.Run("stops when the consumer stops", func(t *testing.T) {
		t.Parallel()
		fsys := fstest.MapFS{
			"alpha/Makefile": {},
			"beta/Makefile":  {},
		}
		have := []string{}
		for path := range makefilesToUpdate(fsys) {
			have = append(have, path)
			break
		}
		want := []string{"alpha/Makefile"}
		must.Eq(t, want, have)
	})
}

func TestReadVersions(t *testing.T) {
	t.Parallel()

	t.Run("Makefile does not exist", func(t *testing.T) {
		t.Parallel()
		fsys := fstest.MapFS{}
		defer func() {
			panicValue := recover()
			panicErr, isErr := panicValue.(error)
			must.True(t, isErr)
			must.ErrorIs(t, panicErr, fs.ErrNotExist)
		}()
		readVersions(fsys)
		t.Fatal("should have panicked")
	})

	t.Run("all variables declared", func(t *testing.T) {
		t.Parallel()
		fsys := fstest.MapFS{
			"Makefile": {Data: []byte(`
RTA_VERSION = 1.2.3
TRIDENT_VERSION = 0.2.1
`[1:])},
		}
		haveRta, haveTrident := readVersions(fsys)
		must.EqOp(t, RtaLine("RTA_VERSION = 1.2.3"), haveRta)
		must.EqOp(t, TridentLine("TRIDENT_VERSION = 0.2.1"), haveTrident)
	})

	t.Run("variable not declared", func(t *testing.T) {
		t.Parallel()
		fsys := fstest.MapFS{
			"Makefile": {Data: []byte(`
RTA_VERSION = 1.2.3
`[1:])},
		}
		defer func() {
			panicValue := recover()
			panicErr, isErr := panicValue.(error)
			must.True(t, isErr)
			must.StrContains(t, panicErr.Error(), "no TRIDENT_VERSION declaration found")
		}()
		readVersions(fsys)
		t.Fatal("should have panicked")
	})
}

func TestReplaceDeclarations(t *testing.T) {
	t.Parallel()

	rtaDeclaration := RtaLine("RTA_VERSION = 1.2.3")
	tridentDeclaration := TridentLine("TRIDENT_VERSION = 0.2.1")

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
