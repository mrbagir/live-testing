BINARY_NAME=live-testing

all: run

run:
	go mod tidy
	go build -o $(BINARY_NAME) 
	./$(BINARY_NAME)

build:
	go mod tidy
	go build -o $(BINARY_NAME)