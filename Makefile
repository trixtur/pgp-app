APP=pgp-encryptor

run:
	go run ./...

build:
	go build -o $(APP)

docker:
	docker build -t $(APP):latest .

up:
	docker compose up --build

down:
	docker compose down

fmt:
	gofmt -s -w .

tidy:
	go mod tidy

