@smoke
Feature: machine-readable status of the current or last Git Town command

  Background:
    Given a Git repo with origin

  Scenario: no saved command
    When I run "git-town status --json"
    Then Git Town prints JSON:
      """
      {"schema_version":1,"state":"none","command":null,"end_branch":null,"recovery_commands":[]}
      """

  Scenario: finished command
    Given I ran "git-town sync"
    When I run "git-town status --json"
    Then Git Town prints JSON:
      """
      {"schema_version":1,"state":"finished","command":"sync","end_branch":null,"recovery_commands":["undo"]}
      """

  Scenario: unfinished command
    Given the branches
      | NAME    | TYPE    | PARENT | LOCATIONS     |
      | feature | feature | main   | local, origin |
    And the commits
      | BRANCH  | LOCATION | MESSAGE                    | FILE NAME        | FILE CONTENT    |
      | main    | local    | conflicting main commit    | conflicting_file | main content    |
      | feature | local    | conflicting feature commit | conflicting_file | feature content |
    And the current branch is "feature"
    And I run "git-town sync"
    When I run "git-town status --json"
    Then Git Town prints JSON:
      """
      {"schema_version":1,"state":"unfinished","command":"sync","end_branch":"feature","recovery_commands":["undo","continue","skip"]}
      """

  Scenario: verbose configuration does not pollute JSON
    When I run "git-town status --json" with these environment variables
      | GIT_TOWN_VERBOSE | true |
    Then Git Town prints JSON:
      """
      {"schema_version":1,"state":"none","command":null,"end_branch":null,"recovery_commands":[]}
      """

  Scenario: outside a Git repository
    Given I am outside a Git repo
    When I run "git-town status --json"
    Then Git Town prints the error:
      """
      this is not a Git repository
      """
    And Git Town prints no stdout

  Scenario: verbose Git configuration does not pollute JSON
    Given Git setting "git-town.verbose" is "true"
    When I run "git-town status --json"
    Then Git Town prints JSON:
      """
      {"schema_version":1,"state":"none","command":null,"end_branch":null,"recovery_commands":[]}
      """

  Scenario: inspecting obsolete configuration without migrating it
    Given Git setting "git-town.sync-before-ship" is "true"
    When I run "git-town status --json"
    Then Git Town prints JSON:
      """
      {"schema_version":1,"state":"none","command":null,"end_branch":null,"recovery_commands":[]}
      """
    And Git setting "git-town.sync-before-ship" is still "true"

  Scenario Outline: invalid configuration fails without changing it
    Given Git setting "<KEY>" is "<VALUE>"
    When I run "git-town status --json"
    Then Git Town prints the error:
      """
      <ERROR>
      """
    And Git Town prints no stdout
    And Git setting "<KEY>" is still "<VALUE>"

    Examples:
      | KEY                                | VALUE   | ERROR                |
      | git-town.auto-sync                 | invalid | invalid              |
      | git-town-branch.feature.branchtype | invalid | unknown branch type  |
      | git-town-branch.feature.branchtype |         | invalid empty branch |
      | git-town-branch..branchtype        | feature | invalid empty branch |
      | git-town-branch.feature.parent     |         | invalid empty parent |
      | git-town-branch..parent            | main    | invalid empty child  |

  Scenario: malformed saved state
    Given I ran "git-town sync"
    And saved Git Town state contains:
      """
      {
      """
    When I run "git-town status --json"
    Then Git Town prints the error:
      """
      unexpected end of JSON input
      """
    And Git Town prints no stdout

  Scenario Outline: conflicting flags
    When I run "git-town status --json <FLAG>"
    Then Git Town prints the error:
      """
      if any flags in the group
      """
    And Git Town prints no stdout

    Examples:
      | FLAG      |
      | --pending |
      | --verbose |

  Scenario: empty saved state
    Given I ran "git-town sync"
    And saved Git Town state contains:
      """
      {}
      """
    When I run "git-town status --json"
    Then Git Town prints the error:
      """
      has no command
      """
    And Git Town prints no stdout
