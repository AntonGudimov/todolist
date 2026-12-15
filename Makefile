.PHONY: fmt fmt-pkg fmt-iam fmt-todolist vet vet-pkg vet-iam vet-todolist lint lint-pkg lint-iam lint-todolist test test-pkg test-iam test-todolist


fmt: fmt-pkg fmt-iam fmt-todolist

fmt-pkg:
	files=$$(gofmt -l pkg) && [ -z "$$files" ] || { printf 'Unformatted Go files:\n%s\n' "$$files"; exit 1; }

fmt-iam:
	cd services/iam && files=$$(gofmt -l .) && [ -z "$$files" ] || { printf 'Unformatted Go files:\n%s\n' "$$files"; exit 1; }

fmt-todolist:
	cd services/todolist && files=$$(gofmt -l .) && [ -z "$$files" ] || { printf 'Unformatted Go files:\n%s\n' "$$files"; exit 1; }

vet: vet-pkg vet-iam vet-todolist

vet-pkg:
	go vet ./pkg/...

vet-iam:
	cd services/iam && go vet ./...

vet-todolist:
	cd services/todolist && go vet ./...

lint: lint-pkg lint-iam lint-todolist

lint-pkg:
	golangci-lint run ./pkg/...

lint-iam:
	cd services/iam && golangci-lint run

lint-todolist:
	cd services/todolist && golangci-lint run

test: test-pkg test-iam test-todolist

test-pkg:
	go test ./pkg/...

test-iam:
	cd services/iam && go test ./...

test-todolist:
	cd services/todolist && go test ./...
