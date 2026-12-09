ifeq ($(OS),Windows_NT)
RTA          = ../rta@$(RTA_VERSION).exe
else
RTA          = ../rta@$(RTA_VERSION)
endif
ALPHASORT    = $(RTA) alphasort
DEADCODE     = $(RTA) --include=go deadcode
GO           = $(RTA) go
GOFUMPT      = $(RTA) gofumpt
GOLANGCILINT = $(RTA) --include=go golangci-lint

${RTA}:
	@$(MAKE) -C ../.. --no-print-directory bootstrap-rta
