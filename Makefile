.PHONY: build-internal-gen
build-internal-gen:
	@ cd internal/gen && go build

.PHONY: gen
gen: build-internal-gen
	@ ./internal/gen/gen

.PHONY: test
test:
	@ go test -count=1 ./...

.PHONY: publish-test-artifacts
publish-test-artifacts:
	@ go run ./internal/ci-report

.PHONY: clear
clear:
	@ rm -f internal/gen/gen
	@ find ball-bearings -name '*.go' ! -name 'generic.go' -delete
	@ find ball-bearings -name '*_test.go' ! -name 'generic_test.go' ! -name 'options_test.go' -delete
