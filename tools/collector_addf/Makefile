RTA_VERSION = 0.43.3
TRIDENT_VERSION = 0.2.1

include ../devtools.mk

ps: ${RTA}
	$(ALPHASORT) fix
	$(GO) run ../format_self/format_self.go
	$(TRIDENT) pitstop --scope=all
	$(DEADCODE) github.com/git-town/git-town/tools/collector_addf
	../ensure_no_files_with_dashes.sh

.DEFAULT_GOAL := ps
