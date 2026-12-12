include ../../versions.mk

ifeq ($(OS),Windows_NT)
RTA          = ../rta@$(RTA_VERSION).exe
TRIDENT      = ../trident@$(TRIDENT_VERSION).exe
else
RTA          = ../rta@$(RTA_VERSION)
TRIDENT      = ../trident@$(TRIDENT_VERSION)
endif
ALPHASORT    = $(RTA) alphasort
DEADCODE     = $(RTA) --include=go deadcode
GO           = $(RTA) go

.DEFAULT_GOAL := ps

# installs the tool binaries using the rules in the root Makefile
${RTA}:
	@$(MAKE) -C ../.. --no-print-directory bootstrap-rta

${TRIDENT}:
	@$(MAKE) -C ../.. --no-print-directory tools/$(notdir $(TRIDENT))
