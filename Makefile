HOSTNAME=michaelfraser99
NAMESPACE=dev
NAME=discord-application
BINARY=terraform-provider-${NAME}
VERSION=0.0.0
OS_ARCH=linux_amd64

default: install

generate:
	go generate ./...

install:
	go install .

test:
	go test -count=1 -parallel=4 ./...

testacc:
	TF_ACC=1 go test -count=1 -parallel=4 -timeout 10m -v ./...

build:
	GOOS=linux GOARCH=amd64 go build -o ${BINARY}

install-provider: build
	mkdir -p ~/.terraform.d/plugins/${HOSTNAME}/${NAMESPACE}/${NAME}/${VERSION}/${OS_ARCH}
	mv ${BINARY} ~/.terraform.d/plugins/${HOSTNAME}/${NAMESPACE}/${NAME}/${VERSION}/${OS_ARCH}