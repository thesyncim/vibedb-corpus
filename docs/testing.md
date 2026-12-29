# Testing & Verification

## Standard Checks

```sh
go vet ./...
GOMAXPROCS=2 go test -race -count=1 ./...
GOMAXPROCS=2 GOEXPERIMENT=simd go test -count=1 ./...
```

## Runnable Example

The root package includes a runnable `example_test.go` exercised automatically by `go test`:

- `corpus`: `ExampleEngine` — builds two corpus generations with full-text and citation-graph indexes, pins generation 5, publishes generation 6 concurrently, and verifies reader snapshot isolation.

## Fuzz Smoke Targets

Run the CI fuzz smoke suite with:

```sh
go test -run=^$ -fuzz=FuzzOpenDelta -fuzztime=2s ./delta
go test -run=^$ -fuzz=FuzzSIMDParity -fuzztime=2s ./deltavec
go test -run=^$ -fuzz=FuzzDecodeHeader -fuzztime=2s ./recfile
go test -run=^$ -fuzz=FuzzOpenBytes -fuzztime=2s ./recfile
go test -run=^$ -fuzz=FuzzDecodeStats -fuzztime=2s ./lexstats
go test -run=^$ -fuzz=FuzzMergeStats -fuzztime=2s ./lexstats
go test -run=^$ -fuzz=^FuzzRoaringPostings$ -fuzztime=2s ./postings
go test -run=^$ -fuzz=^FuzzVRP1BSI$ -fuzztime=2s ./postings
go test -run=^$ -fuzz=^FuzzLeafZoneTableVZM1$ -fuzztime=2s ./zonemap
```

## Benchmarks

Run key benchmarks with Go 1.27 SIMD enabled:

```sh
GOMAXPROCS=2 GOEXPERIMENT=simd go test -run=^$ \
  -bench='BenchmarkBuilderAddDocAndBuild|BenchmarkSearch50kSQ8Dim1024|BenchmarkMergeBaseAndDeltaTopK|BenchmarkBM25Batch4096$|BenchmarkBM25PlusBatch4096$|BenchmarkManifestValidate|BenchmarkParseManifestJSON|BenchmarkNewOrdinalRemap10K|BenchmarkVerifyGraveyard10K|BenchmarkLexSimplex65k_Partitioned_LookupPoint|BenchmarkLexSimplex65k_Global_LookupPoint_SIMD' \
  -benchmem -benchtime=500ms \
  ./delta ./deltavec ./lexstats ./manifest ./compact ./rangeidx
```

Measured Apple M4 Max (`darwin/arm64`, Go 1.27, `GOEXPERIMENT=simd`, `GOMAXPROCS=2`) numbers are recorded in the top-level [README.md](../README.md).

## Cross-Compilation Matrix

```sh
GOOS=linux GOARCH=amd64 GOEXPERIMENT=simd go build ./...
GOOS=linux GOARCH=arm64 go build ./...
GOOS=linux GOARCH=386 go build ./...
GOOS=windows GOARCH=386 go build ./...
GOOS=windows GOARCH=amd64 go build ./...
```

All five targets are verified on every push and pull request in `.github/workflows/ci.yml`.
