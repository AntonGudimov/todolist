.PHONY: fmt fmt-iam vet vet-iam lint lint-iam test test-iam


fmt:
	$(MAKE) fmt-iam

fmt-iam:
	cd services/iam && files=$$(gofmt -l .) && [ -z "$$files" ] || { printf 'Unformatted Go files:\n%s\n' "$$files"; exit 1; }

vet:
	$(MAKE) vet-iam

vet-iam:
	cd services/iam && go vet ./...

lint:
	$(MAKE) lint-iam

lint-iam:
	cd services/iam && golangci-lint run

test:
	$(MAKE) test-iam

test-iam:
	cd services/iam && go test ./...
