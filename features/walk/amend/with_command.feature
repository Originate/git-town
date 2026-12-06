@skipWindows
Feature: amend changes made by a walk command

  Background:
    Given a Git repo with origin
    And the branches
      | NAME     | TYPE    | PARENT | LOCATIONS |
      | branch-1 | feature | main   | local     |
      | branch-2 | feature | main   | local     |
    And the commits
      | BRANCH   | LOCATION | MESSAGE                    | FILE NAME | FILE CONTENT |
      | branch-1 | local    | commit 1\n\nFirst branch.  | file      | content 1\n  |
      | branch-2 | local    | commit 2\n\nSecond branch. | file      | content 2\n  |
    And the current branch is "branch-1" and the previous branch is "branch-2"
    And a formatter with name "format" is installed

  Scenario: amend the tip of each visited branch
    When I run "git-town walk --all --amend format"
    Then Git Town prints:
      """
      Branch walk done.
      """
    And Git Town runs the commands
      | BRANCH   | COMMAND                      |
      | branch-1 | format                       |
      |          | git add .                    |
      |          | git commit --amend --no-edit |
      |          | git checkout branch-2        |
      | branch-2 | format                       |
      |          | git add .                    |
      |          | git commit --amend --no-edit |
      |          | git checkout branch-1        |
    And the current branch is now "branch-1"
    And these commits exist now
      | BRANCH   | LOCATION | MESSAGE  | FILE NAME | FILE CONTENT        |
      | branch-1 | local    | commit 1 | file      | content 1\nnew line |
      | branch-2 | local    | commit 2 | file      | content 2\nnew line |
    And commit "commit 1" on branch "branch-1" now has this full commit message
      """
      commit 1

      First branch.
      """
    And commit "commit 2" on branch "branch-2" now has this full commit message
      """
      commit 2

      Second branch.
      """
    And no uncommitted files exist now

  Scenario: leave commit IDs untouched when the command makes no changes
    Given I ran "git tag original-branch-1 branch-1"
    And I ran "git tag original-branch-2 branch-2"
    When I run "git-town walk --all --amend echo hello"
    Then Git Town prints:
      """
      Branch walk done.
      """
    And Git Town runs the commands
      | BRANCH   | COMMAND               |
      | branch-1 | echo hello            |
      |          | git checkout branch-2 |
      | branch-2 | echo hello            |
      |          | git checkout branch-1 |
    And the current branch is now "branch-1"
    And the initial commits exist now
    And no uncommitted files exist now
    When I run "git branch --format='%(refname:short)' --list branch-1 --points-at original-branch-1"
    Then Git Town prints:
      """
      branch-1
      """
    When I run "git branch --format='%(refname:short)' --list branch-2 --points-at original-branch-2"
    Then Git Town prints:
      """
      branch-2
      """

  Scenario: undo restores the original branch tips
    When I run "git-town walk --all --amend format"
    Then Git Town prints:
      """
      Branch walk done.
      """
    When I run "git-town undo"
    Then Git Town runs the commands
      | BRANCH   | COMMAND                                       |
      | branch-1 | git reset --hard {{ sha-initial 'commit 1' }} |
      |          | git checkout branch-2                         |
      | branch-2 | git reset --hard {{ sha-initial 'commit 2' }} |
      |          | git checkout branch-1                         |
    And the current branch is now "branch-1"
    And the initial commits exist now
    And no uncommitted files exist now

  Scenario: preserve changes that existed before the walk
    Given an uncommitted file "wip" with content "work in progress"
    When I run "git-town walk --all --amend format"
    Then Git Town prints:
      """
      Branch walk done.
      """
    And Git Town runs the commands
      | BRANCH   | COMMAND                      |
      | branch-1 | git add -A                   |
      |          | git stash -m "Git Town WIP"  |
      |          | format                       |
      |          | git add .                    |
      |          | git commit --amend --no-edit |
      |          | git checkout branch-2        |
      | branch-2 | format                       |
      |          | git add .                    |
      |          | git commit --amend --no-edit |
      |          | git checkout branch-1        |
      | branch-1 | git stash pop                |
      |          | git restore --staged .       |
    And the uncommitted file still exists
    And an uncommitted file "wip" exists now
    And these commits exist now
      | BRANCH   | LOCATION | MESSAGE  | FILE NAME | FILE CONTENT        |
      | branch-1 | local    | commit 1 | file      | content 1\nnew line |
      | branch-2 | local    | commit 2 | file      | content 2\nnew line |

  Scenario: a dry run preserves working changes and branch tips
    Given I ran "git tag original-branch-1 branch-1"
    And I ran "git tag original-branch-2 branch-2"
    And an uncommitted file "wip" with content "work in progress"
    When I run "git-town walk --all --dry-run --amend format"
    Then Git Town prints:
      """
      (dry run)
      """
    And Git Town runs the commands
      | BRANCH   | COMMAND                     |
      | branch-1 | git add -A                  |
      |          | git stash -m "Git Town WIP" |
      |          | format                      |
      |          | git checkout branch-2       |
      | branch-2 | format                      |
      |          | git checkout branch-1       |
      | branch-1 | git stash pop               |
      |          | git restore --staged .      |
    And the current branch is now "branch-1"
    And the uncommitted file still exists
    And an uncommitted file "wip" exists now
    And the initial commits exist now
    When I run "git branch --format='%(refname:short)' --list branch-1 --points-at original-branch-1"
    Then Git Town prints:
      """
      branch-1
      """
    When I run "git branch --format='%(refname:short)' --list branch-2 --points-at original-branch-2"
    Then Git Town prints:
      """
      branch-2
      """

  Scenario: retry a failed amendment after fixing the pre-commit hook
    Given a pre-commit hook that always fails
    When I run "git-town walk --all --amend format"
    Then Git Town runs the commands
      | BRANCH   | COMMAND                      |
      | branch-1 | format                       |
      |          | git add .                    |
      |          | git commit --amend --no-edit |
    And Git Town prints the error:
      """
      Error: exit status 1
      """
    And Git Town prints the error:
      """
      git town continue
      """
    And the current branch is still "branch-1"
    And the initial commits exist now
    Given I ran "git config core.hooksPath .git/nonexistent-hooks"
    And I ran "sh -c 'echo hook fix >> file'"
    When I run "git-town continue"
    Then Git Town prints:
      """
      Branch walk done.
      """
    And Git Town runs the commands
      | BRANCH   | COMMAND                      |
      | branch-1 | git add .                    |
      |          | git commit --amend --no-edit |
      |          | git checkout branch-2        |
      | branch-2 | format                       |
      |          | git add .                    |
      |          | git commit --amend --no-edit |
      |          | git checkout branch-1        |
    And the current branch is now "branch-1"
    And these commits exist now
      | BRANCH   | LOCATION | MESSAGE  | FILE NAME | FILE CONTENT                 |
      | branch-1 | local    | commit 1 | file      | content 1\nnew line\nhook fix |
      | branch-2 | local    | commit 2 | file      | content 2\nnew line          |
    And no uncommitted files exist now

  Scenario: preserve initial untracked files hidden by git status
    Given local Git setting "status.showUntrackedFiles" is "no"
    And an uncommitted file "wip" with content "work in progress"
    And I ran "git tag original-branch-1 branch-1"
    And I ran "git tag original-branch-2 branch-2"
    When I run "git-town walk --all --amend echo hello"
    Then Git Town prints:
      """
      Branch walk done.
      """
    And the initial commits exist now
    And the uncommitted file still exists
    And an uncommitted file "wip" exists now
    When I run "git branch --format='%(refname:short)' --list branch-1 --points-at original-branch-1"
    Then Git Town prints:
      """
      branch-1
      """
    When I run "git branch --format='%(refname:short)' --list branch-2 --points-at original-branch-2"
    Then Git Town prints:
      """
      branch-2
      """

  Scenario: refuse to amend a different branch after the command switches branches
    When I run "git-town walk --all --amend -- sh -c 'git checkout branch-2 && format'"
    Then Git Town prints the error:
      """
      cannot amend branch "branch-1" because it is not checked out
      """
    And the current branch is still "branch-2"
    And the initial commits exist now
    And an uncommitted file "file" exists now
    When I run "git diff --cached --name-only"
    Then Git Town prints no output
