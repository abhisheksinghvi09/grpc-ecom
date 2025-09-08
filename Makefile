PROTOC_GEN_GO_ARGS=--go_out=pb --go_opt=paths=source_relative
PROTOC_GEN_GRPC_ARGS=--go-grpc_out=require_unimplemented_servers=false:pb --go-grpc_opt=paths=source_relative

all: build

build:
	protoc $(PROTOC_GEN_GO_ARGS) $(PROTOC_GEN_GRPC_ARGS) proto/user/v1/user.proto
	protoc $(PROTOC_GEN_GO_ARGS) $(PROTOC_GEN_GRPC_ARGS) proto/order/v1/order.proto