.PHONY: dev build clean

dev:
	@bash -c 'go run cmd/server/main.go & (cd web && npm run dev); wait'

build:
	@bash -c 'cd web && npm run build'
	go build -o service-manager cmd/server/main.go

clean:
	rm -rf web/build web/.svelte-kit service-manager
