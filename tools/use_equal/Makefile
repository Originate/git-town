RTA_VERSION = 0.43.3
TRIDENT_VERSION = 0.2.1

include ../devtools.mk

ps: unit
	$(GO) run ../format_unittests/format_unittests.go
	$(GO) run ../format_self/format_self.go
	$(ALPHASORT) fix
	$(TRIDENT) pitstop --scope=all
	$(DEADCODE) github.com/git-town/git-town/tools/use_equal
	../ensure_no_files_with_dashes.sh

unit: ${RTA}  # runs only the unit tests
	$(GO) test ./...

.DEFAULT_GOAL := ps
