include .env

bin-dir:
	mkdir -p ${BINDIR}

build: bin-dir
	go build -o ${BINDIR}/app ${PACKAGE}

install-grpc-deps: bin-dir
	test -f ${BINDIR}/protoc-gen-go || \
		GOBIN=${BINDIR} go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
	test -f ${BINDIR}/protoc-gen-go-grpc || \
		GOBIN=${BINDIR} go install -mod=mod google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1

generate-grpc: bin-dir install-grpc-deps
	mkdir -p pkg/pedigree_v1
	protoc -I api/pedigree/v1 \
	--go_out=pkg/pedigree_v1 --go_opt=paths=source_relative \
	--plugin=protoc-gen-go=${BINDIR}/protoc-gen-go \
	--go-grpc_out=pkg/pedigree_v1 --go-grpc_opt=paths=source_relative \
	--plugin=protoc-gen-go-grpc=${BINDIR}/protoc-gen-go-grpc \
	api/pedigree/v1/pedigree_service.proto

drop-data:
	 sudo rm -r ~/neo4j/data
