include ../../versions.mk
include ../tools.mk

ps: ${RTA} ${TRIDENT}
	$(ALPHASORT) fix
	go run ../format_self/format_self.go
	$(TRIDENT) pitstop --scope=all
	$(DEADCODE) github.com/git-town/git-town/tools/iterate_map
	../ensure_no_files_with_dashes.sh
