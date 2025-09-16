SHELL := /bin/bash
PRODUCT_NAME := gpsdmon
PRODUCT_NAME_CAT := gpsdcat
PRODUCT_NAMEP := ${PRODUCT_NAME}pos
PRODUCT_NAME_CATP := ${PRODUCT_NAME_CAT}pos
BIN := dist/${PRODUCT_NAME}
CBIN := dist/${PRODUCT_NAME_CAT}
BINP := dist/${PRODUCT_NAMEP}
CBINP := dist/${PRODUCT_NAME_CATP}
ENTRY_POINT := ./cmd/${PRODUCT_NAME}
ENTRY_POINT_CAT := ./cmd/${PRODUCT_NAME_CAT}
ENTRY_POINTP := ./cmd/${PRODUCT_NAMEP}
ENTRY_POINT_CATP := ./cmd/${PRODUCT_NAME_CATP}
HASH := $(shell git rev-parse --short HEAD)
COMMIT_DATE := $(shell git show -s --format=%ci ${HASH})
BUILD_DATE := $(shell date '+%Y-%m-%d %H:%M:%S')
VERSION := ${HASH}
LD_FLAGS_ROOT := -s -w -X 'main.buildVersion=${VERSION}' -X 'main.buildDate=${BUILD_DATE}' -X
LD_FLAGS := ${LD_FLAGS_ROOT} 'main.buildName=${PRODUCT_NAME}'
LD_FLAGS_CAT := ${LD_FLAGS_ROOT} 'main.buildName=${PRODUCT_NAME_CAT}'
LD_FLAGSP := ${LD_FLAGS_ROOT} 'main.buildName=${PRODUCT_NAMEP}'
LD_FLAGS_CATP := ${LD_FLAGS_ROOT} 'main.buildName=${PRODUCT_NAME_CATP}'
COMP_BIN := go

ifeq ($(OS),Windows_NT)
	BIN := $(BIN).exe
	CBIN := $(CBIN).exe
endif

.PHONY: build dev devp devc devpc test clean deploy

build:
	mkdir -p dist/
	${COMP_BIN} build -o "${BIN}" -ldflags="${LD_FLAGS}" ${ENTRY_POINT}
	${COMP_BIN} build -o "${CBIN}" -ldflags="${LD_FLAGS_CAT}" ${ENTRY_POINT_CAT}
	${COMP_BIN} build -o "${BINP}" -ldflags="${LD_FLAGSP}" ${ENTRY_POINTP}
	${COMP_BIN} build -o "${CBINP}" -ldflags="${LD_FLAGS_CATP}" ${ENTRY_POINT_CATP}

dev:
	mkdir -p dist/
	${COMP_BIN} build -tags debug -o "${BIN}" -ldflags="${LD_FLAGS}" ${ENTRY_POINT}
	./${BIN}

devc:
	mkdir -p dist/
	${COMP_BIN} build -tags debug -o "${CBIN}" -ldflags="${LD_FLAGS_CAT}" ${ENTRY_POINT_CAT}
	./${CBIN}

devp:
	mkdir -p dist/
	${COMP_BIN} build -tags debug -o "${BINP}" -ldflags="${LD_FLAGSP}" ${ENTRY_POINTP}
	./${BIN}

devpc:
	mkdir -p dist/
	${COMP_BIN} build -tags debug -o "${CBINP}" -ldflags="${LD_FLAGS_CATP}" ${ENTRY_POINT_CATP}
	./${CBIN}

test:
	${COMP_BIN} test ./...

clean:
	${COMP_BIN} clean
	rm -r -f dist/

deploy: build
	sudo cp "${BIN}" /usr/local/bin
	sudo cp "${CBIN}" /usr/local/bin
	sudo cp "${BINP}" /usr/local/bin
	sudo cp "${CBINP}" /usr/local/bin
