BUILD_DIR=build
BIN_NAME=weatherdojo
ENTRY_POINT=./src/main.go

.PHONY: build

all: build

build:
	mkdir -p ${BUILD_DIR}
	go build -o ${BUILD_DIR}/${BIN_NAME} ${ENTRY_POINT}
