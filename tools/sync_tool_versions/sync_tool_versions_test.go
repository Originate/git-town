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
		haveRta, haveTrident := findDeclarations(give)
		must.EqOp(t, RtaLine("RTA_VERSION = 1.2.3"), haveRta)
		must.EqOp(t, TridentLine("TRIDENT_VERSION = 0.1.0"), haveTrident)
	})

	t.Run("finds declarations in the last line", func(t *testing.T) {
		t.Parallel()
		give := "RTA_VERSION = 1.2.3\nTRIDENT_VERSION = 0.1.0"
		haveRta, haveTrident := findDeclarations(give)
		must.EqOp(t, RtaLine("RTA_VERSION = 1.2.3"), haveRta)
		must.EqOp(t, TridentLine("TRIDENT_VERSION = 0.1.0"), haveTrident)
	})

	t.Run("panics for variables without declaration", func(t *testing.T) {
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

	t.Run("emits all Makefiles except the root one and those in skipped directories", func(t *testing.T) {
		t.Parallel()
		rootDir := t.TempDir()
		for _, relativePath := range []string{
			"Makefile",
			"alpha/Makefile",
			"alpha/beta/Makefile",
			"alpha/other.txt",
			"gamma/Makefile.old",
			"node_modules/package/Makefile",
			"vendor/Makefile",
			".git/Makefile",
		} {
			path := filepath.Join(rootDir, relativePath)
			asserts.NoError(os.MkdirAll(filepath.Dir(path), 0o700))
			asserts.NoError(os.WriteFile(path, []byte{}, 0o600))
		}
		have := []string{}
		for path := range makefilesToUpdate(rootDir) {
			have = append(have, path)
		}
		want := []string{
			filepath.Join(rootDir, "alpha", "Makefile"),
			filepath.Join(rootDir, "alpha", "beta", "Makefile"),
		}
		must.Eq(t, want, have)
	})

	t.Run("stops when the consumer stops", func(t *testing.T) {
		t.Parallel()
		rootDir := t.TempDir()
		for _, relativePath := range []string{"alpha/Makefile", "beta/Makefile"} {
			path := filepath.Join(rootDir, relativePath)
			asserts.NoError(os.MkdirAll(filepath.Dir(path), 0o700))
			asserts.NoError(os.WriteFile(path, []byte{}, 0o600))
		}
		have := []string{}
		for path := range makefilesToUpdate(rootDir) {
			have = append(have, path)
			break
		}
		want := []string{filepath.Join(rootDir, "alpha", "Makefile")}
		must.Eq(t, want, have)
	})

	t.Run("directory does not exist", func(t *testing.T) {
		t.Parallel()
		rootDir := filepath.Join(t.TempDir(), "missing")
		defer func() {
			panicValue := recover()
			panicErr, isErr := panicValue.(error)
			must.True(t, isErr)
			must.ErrorIs(t, panicErr, os.ErrNotExist)
		}()
		for range makefilesToUpdate(rootDir) {
			t.Fatal("should not emit any paths")
		}
	})
}

func TestReadVersions(t *testing.T) {
	t.Parallel()

	t.Run("all variables declared", func(t *testing.T) {
		t.Parallel()
		mainMakefilePath := filepath.Join(t.TempDir(), "Makefile")
		makefileContents := `
RTA_VERSION = 1.2.3
TRIDENT_VERSION = 0.2.1
`[1:]
		asserts.NoError(os.WriteFile(mainMakefilePath, []byte(makefileContents), 0o600))
		haveRta, haveTrident := readVersions(mainMakefilePath)
		must.EqOp(t, RtaLine("RTA_VERSION = 1.2.3"), haveRta)
		must.EqOp(t, TridentLine("TRIDENT_VERSION = 0.2.1"), haveTrident)
	})

	t.Run("Makefile does not exist", func(t *testing.T) {
		t.Parallel()
		mainMakefilePath := filepath.Join(t.TempDir(), "Makefile")
		defer func() {
			panicValue := recover()
			panicErr, isErr := panicValue.(error)
			must.True(t, isErr)
			must.ErrorIs(t, panicErr, os.ErrNotExist)
		}()
		readVersions(mainMakefilePath)
		t.Fatal("should have panicked")
	})

	t.Run("variable not declared", func(t *testing.T) {
		t.Parallel()
		mainMakefilePath := filepath.Join(t.TempDir(), "Makefile")
		makefileContents := `
RTA_VERSION = 1.2.3
`[1:]
		asserts.NoError(os.WriteFile(mainMakefilePath, []byte(makefileContents), 0o600))
		defer func() {
			panicValue := recover()
			panicErr, isErr := panicValue.(error)
			must.True(t, isErr)
			must.StrContains(t, panicErr.Error(), "no TRIDENT_VERSION declaration found")
		}()
		readVersions(mainMakefilePath)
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
