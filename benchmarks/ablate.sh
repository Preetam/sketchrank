#!/bin/bash
set -eu
export GOAMD64=v3 GOMAXPROCS=1
go test -c -o ablation *.go
ABLATE=1 taskset -c "${CORE:-1}" ./ablation -test.run '^TestAblation$' -test.v
python3 summarize.py
