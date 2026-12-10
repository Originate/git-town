include ../../versions.make
include ../tools.make

ps:
	$(ALPHASORT) fix
	go run ../format_self/format_self.go
	$(TRIDENT) pitstop --scope=all
	$(DEADCODE) github.com/git-town/git-town/tools/collector_addf
	../ensure_no_files_with_dashes.sh
