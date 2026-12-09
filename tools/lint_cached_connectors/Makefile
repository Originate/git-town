RTA_VERSION = 0.43.3
TRIDENT_VERSION = 0.2.1

RTA          = ../rta@$(RTA_VERSION)
TRIDENT      = ../trident@$(TRIDENT_VERSION)
ALPHASORT    = $(RTA) alphasort
DEADCODE     = $(RTA) deadcode

ps: unit
	$(ALPHASORT) fix
	go run ../format_self/format_self.go
	$(TRIDENT) pitstop --scope=all
	$(DEADCODE) github.com/git-town/git-town/tools/lint_cached_connectors
	../ensure_no_files_with_dashes.sh

unit:  # runs the unit tests
	@env GOGC=off go test ./...

.DEFAULT_GOAL := ps
