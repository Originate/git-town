RTA_VERSION = 0.43.3
TRIDENT_VERSION = 0.2.1

RTA          = ../rta@$(RTA_VERSION)
TRIDENT      = ../trident@$(TRIDENT_VERSION)
ALPHASORT    = $(RTA) alphasort
DEADCODE     = $(RTA) deadcode

help:  # prints all available targets
	@grep -h -E '^[a-zA-Z_-]+:.*?# .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?# "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

ps: unit
	$(ALPHASORT) fix
	go run ../format_self/format_self.go
	$(TRIDENT) pitstop --scope=all
	$(DEADCODE) github.com/git-town/git-town/tools/format_cmp_or
	../ensure_no_files_with_dashes.sh

unit:  # runs only the unit tests
	go test ./...

.DEFAULT_GOAL := help
