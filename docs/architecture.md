# Architecture

`vibedb-corpus` packages the immutable multi-signal corpus engine and its on-disk overlay, manifest, lexical-statistics, record-file, and compaction stack as a pure-Go, zero-CGO module built on `vibekit`, `vibemem`, `vibetin`, `vibegraph`, and `vibevec`.

## Package Layout

```text
vibedb-corpus/
├── builder.go, errors.go, filterset.go, persist.go, search.go, snapshot.go, types.go
├── compact/              Offline base/delta compaction, ordinal remapping, rebase & verification
├── delta/                Immutable VDELTA01 delta segments and stacked overlay views
├── deltavec/             SIMD exact flat vector scan over DeltaStack + deterministic top-K merge
├── index/                SWAR ART, BinaryFuse8/16, Elias-Fano, LearnedCDF (LCI1), TrigramIndex (TRG1)
├── lexstats/             VLXS0001 lexical stats files, BM25/BM25+ SIMD batch kernels, overlays
├── manifest/             Crash-safe MANIFEST-<gen>.json + atomic CURRENT pointer, pins & GC
├── postings/             VRP1 hybrid Roaring/Run/EF posting lists + BSI1/VBD1 bit-sliced indexes
├── rangeidx/             Zero-alloc SIMD DATERANGE / partitioned bi-temporal index (.vrng)
├── recfile/              Immutable VREC0001 sorted binary record files (O(log N) range lookup)
├── smartskip/            VSK1 multi-column smart skip index (Morton/Hilbert + token/trigram filters)
└── zonemap/              24-byte LeafZone summaries + VZM1 table with SIMD boolean pruning
└── internal/
    ├── corpusio/         Shared 64 KiB-aligned read/write/flatset helpers and error mapping
    ├── memlife/          Bounded typed sync.Pool (vibekit/bufpoison) and allocation lifecycle tracker
    ├── storeio/          Minimal read-only sealed mmap, writer file lock, and generation leases
    ├── idxutil/indexfile Atomic temp-file write/sync/rename and counting writer
    └── indexio/          Checksummed buffered reader for persistent range index files
```

## Snapshot Lifecycle

`Engine` owns a single live immutable `Snapshot` generation at a time:

1. A writer constructs a generation via `Builder` (or opens a persisted generation via `OpenSnapshot`), attaching any subset of dense (`vibevec/hnsw`), sparse (`vibevec/sparsevec`), full-text (`vibetin/tin`), late-interaction (`vibevec/colbert`), date-range (`rangeidx`), and property-graph (`vibegraph/graph`) readers.
2. `Engine.Publish` atomically swaps in the new generation while enforcing monotonic generation ordering (`ErrStaleGeneration`).
3. Readers call `Engine.Acquire`, run any number of retrieval and graph-traversal operations against the pinned generation, and `defer snap.Release()`.
4. `Snapshot` coordinates active readers using a lock-free pin counter (`state` atomic word with closing flag in the sign bit) and optional `storeio.GenerationLeases` so retired generations stay valid until the final reader releases.

## Multi-Signal Retrieval & Pushdown

- **Zero-allocation warm path**: `SearchScratch` holds reusable buffers across all retrieval signals. `Snapshot.SearchInto` and the per-signal `Search*Into` methods clear borrowed query references before returning and execute with `0 B/op, 0 allocs/op` on warm calls.
- **Ordinal-bound filtering**: `FilterSet` wraps `vibekit/filterset` over dense 0-based `uint32` ordinals with O(1) cached popcount. Snapshot-bound filter sets created via `Snapshot.NewFilterSet` or `Snapshot.NewFilterSetForDocIDs` carry a generation space token and fail closed with `ErrFilterSetMismatch` when passed to another generation.
- **Fusion**: Results from dense, sparse, and full-text stages merge via `vibevec/hybrid` (`FuseRRFInto` or weighted fusion) with optional `colbert` late-interaction reranking.

## Immutable Overlays & On-Disk Formats

| Package | Magic | Purpose |
| :--- | :--- | :--- |
| `delta` | `VDELTA01` | Immutable append/update/tombstone delta segments stacked into a `DeltaStack` with mmap fault guards |
| `lexstats` | `VLXS0001` | Aggregate and per-term lexical statistics sealed with checksums; merged via `StatsOverlay` and scored with SIMD `BM25Batch` / `BM25PlusBatch` |
| `recfile` | `VREC0001` | Sorted binary key-value record files supporting duplicate keys and contiguous zero-alloc `O(log N)` range lookups |
| `manifest` | `MANIFEST-<gen>.json` | Canonical SHA-256-sealed JSON manifests referencing base segment, ordered non-overlapping deltas, sidecars, shadow bitmaps, and lex stats; atomic `CURRENT` swap under exclusive file lock, reader pins, and reference-set-safe GC |
| `rangeidx` | `.vrng` | Global and partitioned bi-temporal `DATERANGE` GiST indexes with CRC32C-verified crash-safe persistence |
| `index` | `LCI1`, `TRG1` | Piecewise-linear learned CDF index, roaring-backed trigram substring index, plus in-memory/wire `ART`, `BinaryFuse8`/`16`, and `EliasFano` primitives |
| `postings` | `VRP1`, `BSI1`, `VBD1` | Zero-copy hybrid Array/Bitmap/Run/Elias-Fano posting lists and bit-sliced integer/dictionary indexes with SIMD set ops, OLAP aggregates, and top-K |
| `zonemap` | `VZM1` | Columnar 24-byte min/max/Bloom zone-map tables with SIMD-accelerated boolean expression pruning |
| `smartskip` | `VSK1` | Multi-column smart skip index using Morton/Hilbert curves, per-column filters, and token/trigram Bloom filters |
| `compact` | `compact/v1` | Deterministic ordinal remapping, delta rebasing, staging, disk-space preflight, orphan temp sweeping, and equivalence verification |

## Fault Safety & Concurrency

- All mmap-backed readers (`delta.Segment`, `delta.DeltaStack`, `lexstats.StatsFile`, `recfile.Reader`) pin their underlying `storeio.MmapRegion` per call and execute reads inside fault guards (`WithPanicOnFaultRegion`) so external file truncation returns a typed fault error without crashing or leaking pins.
- Single-writer directory locking in `manifest.Manager` uses `storeio.LockWriter` / `storeio.UnlockWriter` backed by OS advisory locks and a process-local identity registry.
- No package imports `C` or uses CGO. Platform-specific code is isolated to build-tagged files (`_unix.go`, `_darwin.go`, `_windows.go`, `_other.go`, `_amd64.go`, `_arm64.go`, `_generic.go`).
