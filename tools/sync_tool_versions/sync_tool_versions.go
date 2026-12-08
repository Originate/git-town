package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/git-town/git-town/v24/pkg/asserts"
)

// names of directories that don't contain Makefiles to synchronize
var skipDirs = []string{".git", "node_modules", "vendor"}

// the version variables to synchronize across all Makefiles
const (
	rtaVersion     VariableName = "RTA_VERSION"
	tridentVersion VariableName = "TRIDENT_VERSION"
)

// VariableName is the name of a variable declared in a Makefile.
type VariableName string

// declarationPrefix provides the beginning of a line that declares this variable.
func (self VariableName) declarationPrefix() string {
	return string(self) + " = "
}

// findDeclarations provides the first lines in the given content
// that declare the RTA_VERSION and TRIDENT_VERSION variables.
func findDeclarations(content string) (string, string) {
	rtaDeclaration := ""
	tridentDeclaration := ""
	for line := range strings.SplitSeq(content, "\n") {
		if rtaDeclaration == "" && strings.HasPrefix(line, rtaVersion.declarationPrefix()) {
			rtaDeclaration = line
		}
		if tridentDeclaration == "" && strings.HasPrefix(line, tridentVersion.declarationPrefix()) {
			tridentDeclaration = line
		}
	}
	return rtaDeclaration, tridentDeclaration
}

func main() {
	rtaDeclaration, tridentDeclaration, err := readCanonicalDeclarations("Makefile")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	asserts.NoError(filepath.WalkDir(".", func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		entryName := entry.Name()
		if slices.Contains(skipDirs, entryName) {
			return filepath.SkipDir
		}
		if entryName != "Makefile" || path == "Makefile" {
			return nil
		}
		info := asserts.NoError1(entry.Info())
		rawContent := asserts.NoError1(os.ReadFile(path))
		newContent, modified := replaceDeclarations(string(rawContent), rtaDeclaration, tridentDeclaration)
		if !modified {
			return nil
		}
		return os.WriteFile(path, []byte(newContent), info.Mode())
	}))
}

// readCanonicalDeclarations provides the declarations of the RTA_VERSION and TRIDENT_VERSION variables in the given Makefile.
func readCanonicalDeclarations(path string) (string, string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", "", fmt.Errorf("cannot read %s: %w", path, err)
	}
	rtaDeclaration, tridentDeclaration := findDeclarations(string(content))
	return rtaDeclaration, tridentDeclaration, nil
}

// replaceDeclarations provides the given content with all declarations
// of the RTA_VERSION and TRIDENT_VERSION variables replaced with the given canonical lines.
func replaceDeclarations(content, rtaDeclaration, tridentDeclaration string) (string, bool) {
	lines := strings.Split(content, "\n")
	modified := false
	for lineIndex, line := range lines {
		canonicalLine := line
		switch {
		case strings.HasPrefix(line, rtaVersion.declarationPrefix()):
			canonicalLine = rtaDeclaration
		case strings.HasPrefix(line, tridentVersion.declarationPrefix()):
			canonicalLine = tridentDeclaration
		}
		if line != canonicalLine {
			lines[lineIndex] = canonicalLine
			modified = true
		}
	}
	if !modified {
		return content, false
	}
	return strings.Join(lines, "\n"), true
}
