ifeq ($(OS),Windows_NT)
  EXE = .exe
else
  EXE =
endif

RTA          = ../rta@$(RTA_VERSION)$(EXE)
TRIDENT      = ../trident@$(TRIDENT_VERSION)$(EXE)
ALPHASORT    = $(RTA) alphasort
DEADCODE     = $(RTA) deadcode

.DEFAULT_GOAL := ps

# installs the tool binaries using the rules in the root Makefile
${RTA}:
	@$(MAKE) -C ../.. --no-print-directory tools/rta@$(RTA_VERSION)

${TRIDENT}:
	@$(MAKE) -C ../.. --no-print-directory tools/trident@$(TRIDENT_VERSION)
