.PHONY: build-internal-gen
build-internal-gen:
	@ cd internal/gen && go build

.PHONY: gen
gen: build-internal-gen
	@ ./internal/gen/gen

.PHONY: test
test:
	@ go test ./...

.PHONY: clear
clear:
	@ rm -f internal/gen/gen
	@ find ball-bearings -name '*.go' ! -name 'generic.go' -delete
	@ find internal/test -name 'build_*_test.go' ! -name 'build_generic_test.go' -delete
