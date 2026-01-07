#!/bin/bash
set -e
SERVICE=$1

mkdir -p ./service/$SERVICE/dot_separated
mkdir -p ./service/$SERVICE/label_only
mkdir -p ./service/$SERVICE/permissions

# Generate call graph for the service
go run ./tools/callgraph \
    -o ./service/$SERVICE/callgraph.dot \
    -service $SERVICE ../internal/service/$SERVICE

# Split the call graph into multiple files based on top-level labels
go run ./tools/split/split_dot.go -i ./service/$SERVICE/callgraph.dot \
    -o ./service/$SERVICE/dot_separated \
    -m ./service/$SERVICE/terraform_resource_mapping.json 

# Extract only labels from each separated dot file
for file in ./service/$SERVICE/dot_separated/*; do 
    go run ./tools/extract_label/extract_labels.go \
        -i $file -service $SERVICE \
        -o ./service/$SERVICE/label_only/ \
        -mapping ./tools/extract_label/service-to-api-call.json
done

# Collect permissions based on the extracted labels
go run ./tools/collect_permissions/main.go \
    -master ./service/$SERVICE/terraform_resource_mapping.json \
    -d ./service/$SERVICE/label_only -o ./service/$SERVICE/permissions -service $SERVICE