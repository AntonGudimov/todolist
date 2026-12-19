.PHONY: fmt vet lint test

MODULES := $(shell go list -f '{{.Dir}}' -m)

fmt:
	@for dir in $(MODULES); do \
		files=$$(cd $$dir && gofmt -l .) && \
		if [ -n "$$files" ]; then printf 'Unformatted Go files in %s:\n%s\n' "$$dir" "$$files"; exit 1; fi; \
	done

vet:
	@for dir in $(MODULES); do \
		(cd $$dir && go vet ./...) || exit 1; \
	done

lint:
	@for dir in $(MODULES); do \
		(cd $$dir && golangci-lint run) || exit 1; \
	done

test:
	@for dir in $(MODULES); do \
		(cd $$dir && go test -timeout 120s -race ./...) || exit 1; \
	done
