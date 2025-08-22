include .env

CSV_FILE=./db/init_data/catalog.csv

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
	mkdir -p pkg/analytics_v1
	protoc -I api/analytics/v1 \
	--go_out=pkg/analytics_v1 --go_opt=paths=source_relative \
	--plugin=protoc-gen-go=${BINDIR}/protoc-gen-go \
	--go-grpc_out=pkg/analytics_v1 --go-grpc_opt=paths=source_relative \
	--plugin=protoc-gen-go-grpc=${BINDIR}/protoc-gen-go-grpc \
	api/analytics/v1/analytics_service.proto

install-migrator: bin-dir
	test -f ${BINDIR}/goose || \
		GOBIN=${BINDIR} $ go install github.com/pressly/goose/v3/cmd/goose@latest

migration-create: bin-dir install-migrator
	${BINDIR}/goose -dir ./db/migrations -s create $(name) sql

migration-up: bin-dir install-migrator
	${BINDIR}/goose -dir ./db/migrations clickhouse "tcp://localhost:9000/default?username=myuser&password=mypassword" up

migration-down: bin-dir install-migrator
	${BINDIR}/goose -dir ./db/migrations clickhouse "tcp://localhost:9000/default?username=myuser&password=mypassword" down

migration-status: bin-dir install-migrator
	${BINDIR}/goose -dir ./db/migrations clickhouse "tcp://localhost:9000/default?username=myuser&password=mypassword" status

migration-version: bin-dir install-migrator
	${BINDIR}/goose -dir ./db/migrations clickhouse "tcp://localhost:9000/default?username=myuser&password=mypassword" version

import-csv:
	cat $(CSV_FILE) | docker exec -i clickhouse-server clickhouse-client \
		--host="localhost" \
		--port="9000" \
		--user="myuser" \
		--password="mypassword" \
		--database="default" \
		--query="INSERT INTO catalog FORMAT CSVWithNames"
