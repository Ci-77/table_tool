
BIN_NAME = table_tool
all:build run

run:
	./bin/$(BIN_NAME)
build:
	go build -o $(BIN_NAME) main.go
	mv $(BIN_NAME) ./bin/
