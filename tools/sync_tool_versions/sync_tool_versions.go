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

// RtaVersion is a line in a Makefile that declares the RTA_VERSION variable.
type RtaVersion string

// TridentVersion is a line in a Makefile that declares the TRIDENT_VERSION variable.
type TridentVersion string

// VariableName is the name of a variable declared in a Makefile.
type VariableName string

// declarationPrefix provides the beginning of a line that declares this variable.
func (self VariableName) declarationPrefix() string {
	return string(self) + " = "
}

// findDeclarations provides the first lines in the given content
// that declare the RTA_VERSION and TRIDENT_VERSION variables.
func findDeclarations(content string) (RtaVersion, TridentVersion, error) {
	var rtaDeclaration RtaVersion
	var tridentDeclaration TridentVersion
	for line := range strings.SplitSeq(content, "\n") {
		if rtaDeclaration == "" && strings.HasPrefix(line, rtaVersion.declarationPrefix()) {
			rtaDeclaration = RtaVersion(line)
		}
		if tridentDeclaration == "" && strings.HasPrefix(line, tridentVersion.declarationPrefix()) {
			tridentDeclaration = TridentVersion(line)
		}
	}
	if rtaDeclaration == "" {
		return rtaDeclaration, tridentDeclaration, fmt.Errorf("no RTA_VERSION declaration found in %s", content)
	}
	if tridentDeclaration == "" {
		return rtaDeclaration, tridentDeclaration, fmt.Errorf("no TRIDENT_VERSION declaration found in %s", content)
	}
	return rtaDeclaration, tridentDeclaration, nil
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
func readCanonicalDeclarations(path string) (RtaVersion, TridentVersion, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", "", fmt.Errorf("cannot read %s: %w", path, err)
	}
	return findDeclarations(string(content))
}

// replaceDeclarations provides the given content with all declarations
// of the RTA_VERSION and TRIDENT_VERSION variables replaced with the given canonical lines.
func replaceDeclarations(content string, rtaDeclaration RtaVersion, tridentDeclaration TridentVersion) (string, bool) {
	lines := strings.Split(content, "\n")
	modified := false
	for lineIndex, line := range lines {
		canonicalLine := line
		switch {
		case strings.HasPrefix(line, rtaVersion.declarationPrefix()):
			canonicalLine = string(rtaDeclaration)
		case strings.HasPrefix(line, tridentVersion.declarationPrefix()):
			canonicalLine = string(tridentDeclaration)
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
