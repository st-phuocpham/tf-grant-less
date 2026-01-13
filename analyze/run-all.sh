#!/bin/bash
for service in $(find ./terraform-provider-aws/internal/service/ -maxdepth 1 -type d | rev | cut -d "/" -f1 | rev | sort); do
    echo "Analyzing service: $service"
    bash ./get-permission-one-service.sh $service
done