package config_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/config"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/shoenig/test/must"
)

func TestNewBranchTypeOverridesFromSnapshot(t *testing.T) {
	t.Parallel()
	snapshot := configdomain.SingleSnapshot{
		"git-town-branch.branch-1.branchtype": "feature",
		"git-town-branch.branch-2.branchtype": "observed",
		"git-town-branch.branch-3.parent":     "main",
		"git-town.prototype-branches":         "foo",
	}
	have, err := config.NewBranchTypeOverridesInSnapshot(snapshot, true, false, nil)
	must.NoError(t, err)
	want := configdomain.BranchTypeOverrides{
		"branch-1": configdomain.BranchTypeFeatureBranch,
		"branch-2": configdomain.BranchTypeObservedBranch,
	}

	must.Eq(t, want, have)
}

func TestReadOnlySnapshotRejectsInvalidEntries(t *testing.T) {
	t.Parallel()
	for _, key := range []configdomain.Key{
		"git-town-branch..branchtype",
		"git-town-branch.feature.branchtype",
		"git-town-branch..parent",
		"git-town-branch.feature.parent",
	} {
		t.Run(key.String(), func(t *testing.T) {
			t.Parallel()
			snapshot := configdomain.SingleSnapshot{key: ""}
			_, err := config.NewPartialConfigFromSnapshot(snapshot, false, false, nil)
			must.Error(t, err)
			must.Eq(t, "", snapshot[key])
		})
	}
}
