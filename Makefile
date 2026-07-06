APP := protoscope

.PHONY: fmt build run test docker docker-grpc grpc-generate clean

fmt:
	gofmt -w *.go

build:
	go build -o $(APP) .

run: build
	./$(APP)

test:
	go test ./...

docker:
	docker compose up -d --build

docker-grpc:
	docker compose -f docker-compose.yml -f docker-compose.grpc.yml up -d --build

grpc-generate:
	protoc \
		--go_out=. --go_opt=module=protoscope \
		--go-grpc_out=. --go-grpc_opt=module=protoscope \
		proto/protoscope.proto

clean:
	rm -f $(APP)
	rm -rf proto/registerspb
