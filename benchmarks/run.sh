#!/bin/bash
set -eu
export GOAMD64=v3 GOMAXPROCS=1
go test -c -o trial *.go
BENCH=1 taskset -c "${CORE:-1}" ./trial -test.run 'Test(Correct|Bench)$' -test.v >validation.txt
python3 analysis.py
