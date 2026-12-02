// Package session — код, сгенерированный из session.proto.
package session

//go:generate sh -c "protoc -I . -I .. --plugin=protoc-gen-go=$(go tool -n protoc-gen-go) --plugin=protoc-gen-go-grpc=$(go tool -n protoc-gen-go-grpc) --plugin=protoc-gen-grpc-gateway=$(go tool -n protoc-gen-grpc-gateway) --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative session.proto"
