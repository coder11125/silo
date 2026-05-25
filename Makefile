.PHONY: dev build run clean

dev:
	cd ui && npm run dev &
	sleep 2
	go run -buildvcs=false ./cmd/silo -dev

build:
	cd ui && npm run build
	go build -buildvcs=false -o silo ./cmd/silo

run:
	./silo

clean:
	rm -f silo
	rm -rf ui/dist
