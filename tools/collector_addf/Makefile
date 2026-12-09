RTA_VERSION = 0.43.3

include ../devtools.mk

fix: ${RTA} # runs all linters and auto-fixes
	$(ALPHASORT) fix
	$(GOFUMPT) -l -w .
	$(GO) run ../format_self/format_self.go

help:  # prints all available targets
	@grep -h -E '^[a-zA-Z_-]+:.*?# .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?# "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

lint: $(RTA) # runs all linters
	$(DEADCODE) github.com/git-town/git-town/tools/collector_addf
	../ensure_no_files_with_dashes.sh
	$(GOLANGCILINT) cache clean
	$(GOLANGCILINT) run

test: lint  # runs all tests

.DEFAULT_GOAL := help
