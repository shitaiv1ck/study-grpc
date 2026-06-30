export PROJECT_ROOT=${shell pwd}
export PROTO_ROOT=${PROJECT_ROOT}/api/proto

protoc-gen:
	@if [ -z "${path}" ]; then \
		echo "pls, try again with path=value, example: path=adder/adder.proto"; \
		exit 1; \
	fi;
	protoc -I ${PROTO_ROOT} --go_out=. --go-grpc_out=. ${path}