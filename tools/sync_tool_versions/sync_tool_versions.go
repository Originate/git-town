package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/git-town/git-town/v24/pkg/asserts"
)

// names of directories that don't contain Makefiles to synchronize
var skipDirs = []string{".git", "node_modules", "vendor"}

// beginnings of the lines that declare the version variables to synchronize across all Makefiles
const (
	rtaDeclarationPrefix     = "RTA_VERSION = "
	tridentDeclarationPrefix = "TRIDENT_VERSION = "
)

// RtaLine is a line in a Makefile that declares the RTA_VERSION variable.
type RtaLine string

// TridentLine is a line in a Makefile that declares the TRIDENT_VERSION variable.
type TridentLine string

// findDeclarations provides the first lines in the given content
// that declare the RTA_VERSION and TRIDENT_VERSION variables.
func findDeclarations(content string) (RtaLine, TridentLine, error) {
	var rtaLine RtaLine
	var tridentLine TridentLine
	for line := range strings.SplitSeq(content, "\n") {
		if rtaLine == "" && strings.HasPrefix(line, rtaDeclarationPrefix) {
			rtaLine = RtaLine(line)
		}
		if tridentLine == "" && strings.HasPrefix(line, tridentDeclarationPrefix) {
			tridentLine = TridentLine(line)
		}
		if rtaLine != "" && tridentLine != "" {
			return rtaLine, tridentLine, nil
		}
	}
	// here we didn't find some of the declarations
	if rtaLine == "" {
		return rtaLine, tridentLine, fmt.Errorf("no RTA_VERSION declaration found in %s", content)
	}
	if tridentLine == "" {
		return rtaLine, tridentLine, fmt.Errorf("no TRIDENT_VERSION declaration found in %s", content)
	}
	return rtaLine, tridentLine, errors.New("unhandled error condition")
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
func readCanonicalDeclarations(path string) (RtaLine, TridentLine, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", "", fmt.Errorf("cannot read %s: %w", path, err)
	}
	return findDeclarations(string(content))
}

// replaceDeclarations provides the given content with all declarations
// of the RTA_VERSION and TRIDENT_VERSION variables replaced with the given canonical lines.
func replaceDeclarations(content string, rtaDeclaration RtaLine, tridentDeclaration TridentLine) (string, bool) {
	lines := strings.Split(content, "\n")
	modified := false
	for lineIndex, line := range lines {
		canonicalLine := line
		switch {
		case strings.HasPrefix(line, rtaDeclarationPrefix):
			canonicalLine = string(rtaDeclaration)
		case strings.HasPrefix(line, tridentDeclarationPrefix):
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
