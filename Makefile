# Vet: the ANTLR-generated parser is excluded (unreachable-code findings we cannot fix by hand;
# regenerating overwrites it). All hand-written packages keep the default vet.
# Same decision as evalang (vet-exclude in its CI call). If a CI workflow is added, pass
# the same package as vet-exclude: github.com/gclkaze/tafexpr/tafexpr/parser
VET_EXCLUDE = github.com/gclkaze/tafexpr/tafexpr/parser

.PHONY: vet
vet:
	go vet $$(go list ./... | grep -v -x -F "$(VET_EXCLUDE)")
