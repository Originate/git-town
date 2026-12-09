RTA_VERSION = 0.43.3
TRIDENT_VERSION = 0.2.1

include ../devtools.mk

ps: unit
	$(ALPHASORT) fix
	$(GO) run ../format_unittests/format_unittests.go
	$(GO) run ../format_self/format_self.go
	$(TRIDENT) pitstop --scope=all
	$(DEADCODE) github.com/git-town/git-town/tools/print_config_exhaustive
	../ensure_no_files_with_dashes.sh

unit: ${RTA}  # runs only the unit tests
	$(GO) test ./...

.DEFAULT_GOAL := ps
