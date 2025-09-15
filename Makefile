SHELL := /bin/bash
PRODUCT_NAME := gpsdmon
PRODUCT_NAME_CAT := gpsdcat
BIN := dist/${PRODUCT_NAME}
CBIN := dist/${PRODUCT_NAME_CAT}
ENTRY_POINT := ./cmd/${PRODUCT_NAME}
ENTRY_POINT_CAT := ./cmd/${PRODUCT_NAME_CAT}
HASH := $(shell git rev-parse --short HEAD)
COMMIT_DATE := $(shell git show -s --format=%ci ${HASH})
BUILD_DATE := $(shell date '+%Y-%m-%d %H:%M:%S')
VERSION := ${HASH}
LD_FLAGS := -s -w -X 'main.buildVersion=${VERSION}' -X 'main.buildDate=${BUILD_DATE}' -X 'main.buildName=${PRODUCT_NAME}'
LD_FLAGS_CAT := -s -w -X 'main.buildVersion=${VERSION}' -X 'main.buildDate=${BUILD_DATE}' -X 'main.buildName=${PRODUCT_NAME_CAT}'
COMP_BIN := go

ifeq ($(OS),Windows_NT)
	BIN := $(BIN).exe
	CBIN := $(CBIN).exe
endif

.PHONY: build dev devc test clean deploy d

build:
	mkdir -p dist/
	${COMP_BIN} build -o "${BIN}" -ldflags="${LD_FLAGS}" ${ENTRY_POINT}
	${COMP_BIN} build -o "${CBIN}" -ldflags="${LD_FLAGS_CAT}" ${ENTRY_POINT_CAT}

dev:
	mkdir -p dist/
	${COMP_BIN} build -tags debug -o "${BIN}" -ldflags="${LD_FLAGS}" ${ENTRY_POINT}
	./${BIN}

devc:
	mkdir -p dist/
	${COMP_BIN} build -tags debug -o "${CBIN}" -ldflags="${LD_FLAGS_CAT}" ${ENTRY_POINT_CAT}
	./${CBIN}

test:
	${COMP_BIN} test

clean:
	${COMP_BIN} clean
	rm -r -f dist/

deploy: build
	sudo cp "${BIN}" /usr/local/bin
	sudo cp "${CBIN}" /usr/local/bin
