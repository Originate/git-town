package opcodes

import (
	"errors"
	"fmt"

	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/vm/shared"
)

// ValidateCleanWorktreeForAmend prevents an amendment walk from carrying unrelated changes into a commit.
type ValidateCleanWorktreeForAmend struct {
	BeforeFirstCheckout bool
	Branch              gitdomain.LocalBranchName
}

func (self *ValidateCleanWorktreeForAmend) Run(args shared.RunArgs) error {
	if args.Config.Value.NormalConfig.DryRun {
		return nil
	}
	if err := validateWalkAmendBranch(args, self.Branch); err != nil {
		return err
	}
	hasChanges, err := args.Git.HasUncommittedChangesIgnoringSubmoduleWorktrees(args.Backend)
	if err != nil {
		return err
	}
	if hasChanges {
		return errors.New(messages.WalkAmendRequiresCleanWorktree)
	}
	return nil
}

func validateWalkAmendBranch(args shared.RunArgs, branch gitdomain.LocalBranchName) error {
	currentBranch, err := args.Git.CurrentBranchFromHEAD(args.Backend)
	if err != nil {
		return err
	}
	if !currentBranch.EqualSome(branch) {
		return fmt.Errorf(messages.WalkAmendBranchNotCheckedOut, branch)
	}
	return nil
}
