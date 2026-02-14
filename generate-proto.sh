#!/bin/bash

# Generate all protobuf files dynamically
echo "Generating protobuf files..."

PROTO_FILES=$(find proto -name "*.proto" -type f)

if [ -z "$PROTO_FILES" ]; then
    echo "No .proto files found in the proto directory!"
    exit 1
fi

echo "Found proto files:"
echo "$PROTO_FILES"
echo ""

protoc \
 -I proto \
 --go_out=paths=source_relative:pkg/pb \
 --go-grpc_out=paths=source_relative:pkg/pb \
 $PROTO_FILES

echo "Protobuf generation completed!"
