RTA          = ../rta@$(RTA_VERSION)
TRIDENT      = ../trident@$(TRIDENT_VERSION)
ALPHASORT    = $(RTA) alphasort
DEADCODE     = $(RTA) deadcode

.DEFAULT_GOAL := ps

# installs the tool binaries using the rules in the root Makefile
${RTA}:
	@$(MAKE) -C ../.. tools/rta@$(RTA_VERSION)

${TRIDENT}:
	@$(MAKE) -C ../.. tools/trident@$(TRIDENT_VERSION)
