# vibedb-corpus

Pure-Go, zero-CGO immutable multi-signal corpus engine combining full-text BM25, dense vector ANN, sparse vectors, ColBERT late-interaction reranking, date-range filtering, and property-graph traversal in a single generation-pinned read snapshot — alongside its crash-safe overlay, manifest, lexical-statistics, record-file, and compaction stack.

Built on [`vibekit`](https://github.com/thesyncim/vibekit), [`vibemem`](https://github.com/thesyncim/vibemem), [`vibetin`](https://github.com/thesyncim/vibetin), [`vibegraph`](https://github.com/thesyncim/vibegraph), and [`vibevec`](https://github.com/thesyncim/vibevec).

## Guarantees

- **Go 1.27+, zero CGO**: builds cleanly across `linux/amd64` (`GOEXPERIMENT=simd`), `linux/arm64`, `linux/386`, `windows/386`, and `windows/amd64`.
- **Zero steady-state allocations**: warm `SearchInto`, `deltavec` scan/merge, `lexstats` SIMD BM25/BM25+ scoring, `manifest` validation, `compact` verification, and `recfile` range lookups execute at `0 B/op`, `0 allocs/op`.
- **Lock-free generation isolation**: `Engine.Acquire` pins an immutable `Snapshot` spanning search indexes and graph views while writers concurrently build and publish newer generations.
- **Fault-guarded mmap readers**: `delta`, `lexstats`, and `recfile` pin their underlying read-only `MmapRegion` per call and guard reads against external file truncation.
- **Crash-safe publication**: `manifest` seals each `MANIFEST-<gen>.json` with a canonical SHA-256 digest, swaps `CURRENT` atomically under an exclusive directory lock, and performs reference-set-safe garbage collection.

## Packages

| Package | Purpose |
| :--- | :--- |
| [`corpus`](types.go) | `Builder`, `Engine`, `Snapshot`, `FilterSet`, `SearchScratch`, and multi-signal search / persistence over `vibevec`, `vibetin`, and `vibegraph` |
| [`delta`](delta/) | Immutable `VDELTA01` delta segments and layered `DeltaStack` views with shadowing and tombstones |
| [`deltavec`](deltavec/) | SIMD exact flat vector scan (`Float32` / fused query × `SQ8`) over `DeltaStack` and deterministic top-K merge with base results |
| [`lexstats`](lexstats/) | `VLXS0001` lexical statistics files, `StatsOverlay` reconciliation, and SIMD `BM25Batch` / `BM25PlusBatch` scoring |
| [`manifest`](manifest/) | Crash-safe `MANIFEST-<gen>.json` + atomic `CURRENT` pointer, SHA-256 artifact pinning, reader pins, rollback, and GC |
| [`recfile`](recfile/) | Immutable `VREC0001` sorted binary record files supporting duplicate keys and contiguous `O(log N)` range lookups |
| [`compact`](compact/) | Deterministic ordinal remapping, delta rebasing, graveyard verification, disk-space preflight, staging, and equivalence verification |
| [`rangeidx`](rangeidx/) | Zero-allocation, SIMD-accelerated bi-temporal `DATERANGE` / discrete interval index (`RangeIndex`, `PartitionedRangeIndex`) with crash-safe `.vrng` persistence |
| [`index`](index/) | Zero-allocation in-memory and wire-serializable index primitives: SWAR `ART`, `BinaryFuse8`/`BinaryFuse16` filters, `EliasFano` monotone sequences with intersection, `LearnedCDF` (`LCI1`), and `TrigramIndex` (`TRG1`) |
| [`postings`](postings/) | Zero-copy, fail-closed `VRP1` hybrid Roaring/Run/Elias-Fano posting lists with SIMD set operations, plus `BSI1`/`VBD1` bit-sliced integer/dictionary indexes with compound predicates, OLAP aggregates, and top-K |
| [`zonemap`](zonemap/) | Fixed 24-byte `LeafZone` min/max/Bloom summaries and `VZM1` columnar `LeafZoneTable` with SIMD-accelerated boolean expression pruning (`amd64`/`arm64` + scalar fallback) |
| [`smartskip`](smartskip/) | `VSK1` multi-column smart skip index using Morton/Hilbert space-filling curves, per-column filters, and case-folded token/trigram Bloom filters for `LIKE` pruning |

Internal support packages under `internal/`:
- `internal/corpusio` — shared read/write/flatset helpers and error mapping
- `internal/storeio` — minimal self-contained read-only sealed mmap, writer file lock, and generation leases
- `internal/memlife` — bounded typed `sync.Pool` (`vibekit/bufpoison`) and allocation lifecycle tracker
- `internal/idxutil/indexfile` — atomic temp-file write/sync/rename and counting writer
- `internal/indexio` — checksummed buffered reader for persistent range index files

## Quickstart

```go
package main

import (
	"fmt"

	corpus "github.com/thesyncim/vibedb-corpus"
	"github.com/thesyncim/vibegraph/graph"
)

func main() {
	gb := graph.NewMemoryBuilder(1)
	n1, _ := gb.AddNode(graph.NodeMeta{KeyHash: 101, Kind: 1, ToDay: graph.UnknownDay})
	n2, _ := gb.AddNode(graph.NodeMeta{KeyHash: 102, Kind: 1, ToDay: graph.UnknownDay})
	_ = gb.AddEdge(n1, graph.Edge{Target: n2, Span: graph.InvalidSpanID, Type: 1, Confidence: 255})
	g, _ := gb.Build()

	b, _ := corpus.NewBuilder(corpus.BuildOptions{Generation: 1, Text: &corpus.TextOptions{}})
	_ = b.Add(corpus.Document{ID: 101, Text: "tenant eviction notice period"})
	_ = b.Add(corpus.Document{ID: 102, Text: "notice period for commercial leases"})
	_ = b.SetGraph(g)
	snap, _ := b.Build()

	engine, _ := corpus.NewEngine(snap, corpus.EngineOptions{})
	defer engine.Close()

	s, _ := engine.Acquire()
	defer s.Release()

	hits, _ := s.Search(&corpus.Query{Text: "eviction", TopK: 5})
	fmt.Printf("gen=%d top=%d\n", s.Generation(), hits[0].DocID)
}
```

See the runnable `ExampleEngine` test in [`example_test.go`](example_test.go).

## Benchmarks

Measured on **Apple M4 Max** (`darwin/arm64`), **Go 1.27.0**, `GOEXPERIMENT=simd`, `GOMAXPROCS=2`, `-benchmem -benchtime=500ms`:

| Benchmark | Time / op | B/op | allocs/op | Extra |
| :--- | ---: | ---: | ---: | :--- |
| `deltavec`: `Search50kSQ8Dim1024/dot` | 5.18 ms | 0 | 0 | `p50=4.975 ms`, `p99=13.06 ms` |
| `deltavec`: `Search50kSQ8Dim1024/l2` | 6.98 ms | 0 | 0 | `p50=6.626 ms`, `p99=13.16 ms` |
| `deltavec`: `Search50kSQ8Dim1024/cosine` | 7.80 ms | 0 | 0 | `p50=7.235 ms`, `p99=15.43 ms` |
| `deltavec`: `MergeBaseAndDeltaTopK` | 2,297 ns | 0 | 0 | |
| `lexstats`: `BM25Batch4096` | 4,220 ns | 0 | 0 | |
| `lexstats`: `BM25PlusBatch4096` | 4,529 ns | 0 | 0 | |
| `manifest`: `ManifestValidate` | 11,258 ns | 0 | 0 | |
| `manifest`: `ParseManifestJSON` | 21,643 ns | 8,441 | 6 | `256.21 MB/s` |
| `compact`: `VerifyGraveyard10K` | 102,768 ns | 0 | 0 | |
| `compact`: `NewOrdinalRemap10K` | 98,071 ns | 286,801 | 3 | |
| `rangeidx`: `LexSimplex65k_Partitioned_LookupPoint` | 26.54 ns | 0 | 0 | |
| `rangeidx`: `LexSimplex65k_Global_LookupPoint_SIMD` | 22,825 ns | 0 | 0 | |
| `delta`: `BuilderAddDocAndBuild` | 85,009 ns | 106,400 | 64 | |

## Documentation

- [docs/README.md](docs/README.md)
- [docs/architecture.md](docs/architecture.md)
- [docs/api.md](docs/api.md)
- [docs/testing.md](docs/testing.md)

## License

MIT — see [LICENSE](LICENSE).
