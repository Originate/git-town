package print

import (
	"errors"
	"fmt"
	"os"

	"github.com/git-town/git-town/v24/pkg/colors"
)

// Error prints the given error message to the console.
func Error(err error) {
	if stderrError, hasStderrError := errors.AsType[*StderrError](err); hasStderrError {
		fmt.Fprintln(os.Stderr, colors.BoldRed().Styled("\nError: "+stderrError.Error()+"\n"))
		return
	}
	fmt.Println(colors.BoldRed().Styled("\nError: " + err.Error() + "\n"))
}

// StderrError keeps machine-readable stdout separate from command failures.
type StderrError struct {
	Err error
}

func (self *StderrError) Error() string {
	return self.Err.Error()
}

func (self *StderrError) Unwrap() error {
	return self.Err
}
