Feature: stop on a real conflict when the parent already merged a conflicting change from main

  Background:
    Given a Git repo with origin
    And the commits
      | BRANCH | LOCATION      | MESSAGE     | FILE NAME | FILE CONTENT   |
      | main   | local, origin | main commit | file      | line 1\nline 2 |
    And the branches
      | NAME     | TYPE    | PARENT | LOCATIONS     |
      | branch-1 | feature | main   | local, origin |
    And the commits
      | BRANCH   | LOCATION      | MESSAGE         | FILE NAME   | FILE CONTENT     |
      | branch-1 | local, origin | branch-1 commit | branch_file | branch-1 content |
    And the branches
      | NAME     | TYPE    | PARENT   | LOCATIONS     |
      | branch-2 | feature | branch-1 | local, origin |
    And the commits
      | BRANCH   | LOCATION      | MESSAGE         | FILE NAME | FILE CONTENT                       |
      | branch-2 | local, origin | branch-2 commit | file      | line 1\nline 2 changed by branch-2 |
      | main     | local, origin | main update     | file      | line 1\nline 2 changed by main     |
    And Git setting "git-town.sync-feature-strategy" is "merge"
    And I ran "git-town sync" on branch "branch-1"
    And the current branch is "branch-2"
    When I run "git-town sync"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH   | COMMAND                           |
      | branch-2 | git fetch --prune --tags          |
      |          | git checkout branch-1             |
      | branch-1 | git checkout branch-2             |
      | branch-2 | git merge --no-edit --ff branch-1 |
      |          | git checkout --ours file          |
      |          | git add file                      |
      |          | git commit --no-edit              |
      |          | git push                          |
    And Git Town prints:
      """
      CONFLICT (content): Merge conflict in file
      """
    And no merge is now in progress
    And these commits exist now
      | BRANCH   | LOCATION      | MESSAGE                               |
      | main     | local, origin | main commit                           |
      |          |               | main update                           |
      | branch-1 | local, origin | branch-1 commit                       |
      |          |               | Merge branch 'main' into branch-1     |
      | branch-2 | local, origin | branch-2 commit                       |
      |          |               | Merge branch 'branch-1' into branch-2 |
    And file "file" now has content:
      """
      line 1
      line 2 changed by branch-2
      """

  Scenario: undo
    When I run "git-town undo"
    Then Git Town runs the commands
      | BRANCH   | COMMAND                                         |
      | branch-2 | git reset --hard {{ sha 'branch-2 commit' }}    |
      |          | git push --force-with-lease --force-if-includes |
    And no merge is now in progress
    And the initial branches and lineage exist now
    And the initial commits exist now
