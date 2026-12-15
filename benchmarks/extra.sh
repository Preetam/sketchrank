#!/bin/bash
set -eu
export GOAMD64=v3 GOMAXPROCS=1
go test -c -o trial_extra *.go
INGEST=1 taskset -c "${CORE:-1}" ./trial_extra -test.run 'Test(Streaming|Saturation|Overflow|Ingest)$' -test.v >extra.txt
(cd ../proof && lake env lean SketchRank/Packed.lean) >audit.txt
