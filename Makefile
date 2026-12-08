.PHONY: build test lint license-check image chart-lint chart-test

build:
	CGO_ENABLED=0 go build -o bin/credential-provider-aws ./cmd/credential-provider-aws

test:
	CGO_ENABLED=0 go test ./...

lint: license-check
	golangci-lint run
	go vet ./...
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "$$out"; exit 1; fi

license-check:
	hack/check-license-header.sh

image:
	docker build -t credential-provider-aws:dev .

chart-lint:
	helm lint charts/credential-provider-aws --set 'allowedRoles[0]=arn:aws:iam::222222222222:role/vela-{cluster}' -n vela-system

chart-test:
	CGO_ENABLED=0 go test ./test/chart/
