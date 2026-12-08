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
var versionVariables = []VariableName{"RTA_VERSION", "TRIDENT_VERSION"}

// VariableName is the name of a variable declared in a Makefile.
type VariableName string

// declarationPrefix provides the beginning of a line that declares this variable.
func (self VariableName) declarationPrefix() string {
	return string(self) + " = "
}

// findDeclarations provides, for each of the given variables,
// the first line in the given content that declares it.
func findDeclarations(content string, variables []VariableName) map[VariableName]string {
	result := make(map[VariableName]string, len(variables))
	for line := range strings.SplitSeq(content, "\n") {
		for _, variable := range variables {
			if _, alreadyFound := result[variable]; alreadyFound {
				continue
			}
			if strings.HasPrefix(line, variable.declarationPrefix()) {
				result[variable] = line
			}
		}
	}
	return result
}

func main() {
	canonicalLines, err := readCanonicalDeclarations("Makefile", versionVariables)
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
		newContent, modified := replaceDeclarations(string(rawContent), canonicalLines)
		if !modified {
			return nil
		}
		return os.WriteFile(path, []byte(newContent), info.Mode())
	}))
}

// readCanonicalDeclarations provides the content of each of the given variables in the given Makefile.
func readCanonicalDeclarations(path string, variables []VariableName) (map[VariableName]string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", path, err)
	}
	declarations := findDeclarations(string(content), variables)
	missingVariables := []string{}
	for _, variable := range variables {
		if _, hasDeclaration := declarations[variable]; !hasDeclaration {
			missingVariables = append(missingVariables, string(variable))
		}
	}
	if len(missingVariables) > 0 {
		return nil, fmt.Errorf("%s does not declare these variables: %s", path, strings.Join(missingVariables, ", "))
	}
	return declarations, nil
}

// replaceDeclarations provides the given content with all declarations
// of the given variables replaced with their canonical lines.
func replaceDeclarations(content string, canonicalLines map[VariableName]string) (string, bool) {
	lines := strings.Split(content, "\n")
	modified := false
	for lineIndex, line := range lines {
		for variable, canonicalLine := range canonicalLines {
			if !strings.HasPrefix(line, variable.declarationPrefix()) {
				continue
			}
			if line != canonicalLine {
				lines[lineIndex] = canonicalLine
				modified = true
			}
			break
		}
	}
	if !modified {
		return content, false
	}
	return strings.Join(lines, "\n"), true
}
