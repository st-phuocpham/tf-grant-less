#!/bin/bash
TF_GRANT_LESS_DIR="/Users/phuoc.pham/localdata/projects/tf-grant-less/assets"
for service in $(find ../internal/service/ -maxdepth 1 -type d | rev | cut -d "/" -f1 | rev); do
    mkdir -p $TF_GRANT_LESS_DIR/$service
    rsync -av --delete ./service/$service/permissions/ $TF_GRANT_LESS_DIR/$service/
done