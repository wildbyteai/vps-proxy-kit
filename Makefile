.PHONY: test check build

test:
	go test -race ./...

check: test
	go vet ./...
	go run ./cmd/vps-proxy-sub -config configs/config.test.json check
	python3 skills/vps-proxy/scripts/check-skill.py skills/vps-proxy
	python3 scripts/check-public.py .

build:
	CGO_ENABLED=0 go build -trimpath -o bin/vps-proxy-sub ./cmd/vps-proxy-sub
