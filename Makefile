.PHONY: fmt vet test

LOCAL_GOCACHE := $(CURDIR)/.gocache
LOCAL_GOMODCACHE := $(CURDIR)/.gomodcache
GOENV := GOCACHE=$(LOCAL_GOCACHE) GOMODCACHE=$(LOCAL_GOMODCACHE) GOTOOLCHAIN=local
MOD_FLAG ?= -mod=readonly

fmt:
	@mkdir -p $(LOCAL_GOCACHE) $(LOCAL_GOMODCACHE)
	$(GOENV) go fmt ./...

vet:
	@mkdir -p $(LOCAL_GOCACHE) $(LOCAL_GOMODCACHE)
	$(GOENV) go vet $(MOD_FLAG) ./...

test: fmt vet
	@mkdir -p $(LOCAL_GOCACHE) $(LOCAL_GOMODCACHE)
	$(GOENV) go mod verify
	$(GOENV) go test $(MOD_FLAG) ./...

gosec:
	gosec -exclude-dir=.gocache -exclude-dir=.gopath -exclude-dir=.gomodcache -exclude-dir=.git ./...
	govulncheck -scan module

go-tools:
	go install github.com/securego/gosec/v2/cmd/gosec@latest
	go install golang.org/x/vuln/cmd/govulncheck@latest
