#!/usr/bin/env bash

set -e

curl -X POST \
    --url http://127.0.0.1:8080/api/v1/jsonrpc \
    --data '{
        "id": "86a91eee-a2eb-463f-b61c-5ddc5a0dd335",
        "method": "library.GetBook",
        "params": {
            "isbn": "978-3-16-148410-0"
        }
    }'