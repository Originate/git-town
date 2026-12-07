package dialogcomponents

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

// NewProgram creates the Bubbletea program for the dialog with the given name.
//
// If the given test input exists, the program receives the keystrokes from it
// instead of from the terminal, and doesn't render the dialog.
// The renderer prints frames on a timer,
// so whether the dialog would appear in the output of an end-to-end test
// depends on how fast the machine running the test processes the test input.
// Not rendering the dialog in end-to-end tests makes their output deterministic.
func NewProgram(model tea.Model, dialogName string, testInputOpt Option[Input]) *tea.Program {
	testInput, hasTestInput := testInputOpt.Get()
	if !hasTestInput {
		return tea.NewProgram(model)
	}
	if dialogName != testInput.StepName {
		panic(fmt.Sprintf("mismatching dialog names: want %q but have %q", dialogName, testInput.StepName))
	}
	program := tea.NewProgram(model, tea.WithInput(nil), tea.WithoutRenderer())
	go func() {
		for _, message := range testInput.Messages {
			program.Send(message)
		}
	}()
	return program
}
