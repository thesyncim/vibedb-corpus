# Documentation

- [Architecture](architecture.md) — `corpus` snapshot lifecycle, multi-signal retrieval pipeline, immutable `delta` / `deltavec` / `lexstats` overlays, `manifest` durability protocol, `compact` rebase/verification, `recfile`, `index` / `postings` / `zonemap` / `smartskip` primitives, and internal support packages.
- [API Reference](api.md) — exported types, constructors, methods, and options across `corpus`, `compact`, `delta`, `deltavec`, `index`, `lexstats`, `manifest`, `postings`, `rangeidx`, `recfile`, `smartskip`, and `zonemap`.
- [Testing & Verification](testing.md) — unit tests, `-race`, `GOEXPERIMENT=simd`, runnable example, fuzz smoke targets, benchmarks, and cross-compilation matrix.
