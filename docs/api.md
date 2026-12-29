# API Reference

## Package `corpus` (`github.com/thesyncim/vibedb-corpus`)

### Lifecycle & Engine

- `NewBuilder(opts BuildOptions) (*Builder, error)` — constructs one immutable generation in memory.
  - `Add(doc Document) error`
  - `SetGraph(reader *graph.Reader) error`
  - `Build() (*Snapshot, error)` / `Discard()`
- `NewEngine(initial *Snapshot, opts EngineOptions) (*Engine, error)` — manages a live `Snapshot` with concurrent lock-free reader pinning.
  - `Acquire() (*Snapshot, error)` — pins the current generation; callers must call `Release()`.
  - `Publish(next *Snapshot) error` — atomically publishes a newer generation (`ErrStaleGeneration` if not strictly newer).
  - `Generation() (uint64, bool)`
  - `Close() error`
- `Snapshot`
  - `Release()` / `Close() error` (`ErrManagedSnapshot` if owned by an `Engine`)
  - `Generation() uint64`
  - `Graph() *graph.Reader`
  - `NewFilterSet() *FilterSet` / `NewFilterSetForDocIDs(ids []uint64) (*FilterSet, error)`
  - `Search(q *Query) ([]SearchResult, error)`
  - `SearchInto(q *Query, scratch *SearchScratch, dst []SearchResult) ([]SearchResult, error)`
  - `Save(dir string, opts SaveOptions) error`
- `OpenSnapshot(dir string, opts OpenOptions) (*Snapshot, error)`

### Types & Options

- `Document`, `Query`, `DenseQuery`, `SparseQuery`, `ColBERTQuery`, `SparseVector`, `SearchResult`, `SearchScratch`
- `BuildOptions`, `TextOptions`, `DenseOptions`, `SparseOptions`, `ColBERTOptions`, `RangeOptions`, `EngineOptions`, `SnapshotOptions`, `SaveOptions`, `OpenOptions`, `SparseSearchOptions`
- `FusionMode`, `ScoreNorm`, `ScoringWeights`, `Metric`, `DenseQuantization`, `SparseQuantization`, `ColBERTQuantization`
- `DateRange`, `DaysFromDate(year, month, day int) (graph.Day, error)`, `DateFromDays(d graph.Day) (year, month, day int)`
- `FilterSet`, `FilterFunc`, `AndFilterSetsInto`, `AndNotFilterSetsInto`, `OrFilterSetsInto`
- `LeaseStats`, `Stats`, `DefaultRRFK`

## Package `delta` (`github.com/thesyncim/vibedb-corpus/delta`)

- `Builder` (`BuilderConfig`) — builds immutable `VDELTA01` segments with postings, doc metadata, tombstones, and optional quantized (`Float32` / `SQ8`) vectors.
- `Segment` / `PinnedSegment` — mmap-backed read-only delta segment with fault guards.
- `DeltaStack` / `PinnedStack` / `SegmentView` — layered view across ordered immutable delta segments handling shadowing and tombstones.
- `SweepOrphanTemps(dir string) (int, error)` — cleans up interrupted `.tmp-vdelta-*` staging files.

## Package `deltavec` (`github.com/thesyncim/vibedb-corpus/deltavec`)

- `Query`, `Metric`, `SearchScratch`, `OrdinalFilter`, `FilterFunc`
- `DeltaHit`, `BaseHit`, `MergedHit`
- `LiveVectorCount(stack *delta.DeltaStack) (uint64, error)`
- Exact SIMD flat scan (`Float32` and fused query × `SQ8` kernels on `arm64`/`amd64` with scalar fallback) and deterministic top-K merge with base vector results.

## Package `lexstats` (`github.com/thesyncim/vibedb-corpus/lexstats`)

- `Builder` (`BuilderConfig`) — writes `VLXS0001` lexical statistics files.
- `StatsFile` — mmap-backed reader with fault-guarded section reads.
- `StatsOverlay` (`OverlayOptions`, `BaseCorpusStats`, `BaseTermStats`) — reconciles base stats with delta overlays.
- `BM25`, `BM25Boosted`, `BM25Plus`, `IDF`, `RSJIDF`, `AvgDocLenFrom`
- `BM25Batch`, `BM25PlusBatch` — SIMD-accelerated batch scoring kernels (`arm64`/`amd64` with scalar fallback).
- `SweepOrphanTemps(dir string) (int, error)`

## Package `manifest` (`github.com/thesyncim/vibedb-corpus/manifest`)

- `GenerationManifest`, `ArtifactRef`, `DeltaRef`, `SidecarRef`, `LexStats`, `RollbackMeta`, `StagedCandidate`, `GCReport`, `Stats`
- `Manager` (`OpenOption`) — exclusive-locked publisher with staging, atomic `CURRENT` swap, rollback, and reference-set-safe garbage collection.
- `Reader`, `ReaderPin`, `PinnedGeneration` — lock-free reader pinning over published manifests.
- `HashFile`, `ManifestFilename`, `ParseManifestFilename`, `ValidateRelativePath`, `ValidateSHA256`

## Package `recfile` (`github.com/thesyncim/vibedb-corpus/recfile`)

- `Config`, `Header`, `EncodeHeader`
- `WriteFile(path string, cfg Config, fn func(w *Writer) error) error` / `Writer`
- `Reader` (`OpenOption`) — mmap-backed sorted record file reader supporting duplicate keys and contiguous zero-allocation `O(log N)` range lookups.

## Package `compact` (`github.com/thesyncim/vibedb-corpus/compact`)

- `OrdinalRemap`, `RemapEntry`, `RemapSidecarSchemaTag`, `ParseRemapSidecarSchemaTag`
- `RebaseDelta(seg *delta.Segment, remap *OrdinalRemap, opts ...RebaseOption) ([]byte, delta.DeltaSummary, error)`
- `SegmentBase`, `BaseReader`, `BaseOptions`, `DeltaOptions`, `View`, `Doc`, `Vector`
- `WriteGraveyardFile`, `ReadGraveyardFile`, `GraphLevel`
- `StagedCompaction`, `StageOptions`, `Preflight`, `SweepOrphanTemps`
- `VerifyOptions`, `EquivalenceReport`, `Digests`, `SetDigest`

## Package `rangeidx` (`github.com/thesyncim/vibedb-corpus/rangeidx`)

- `DateRange` (`NewDateRange`, `ParseDateRange`, `EmptyRange`, `NegInfDay`, `PosInfDay`, `MinFiniteDay`, `MaxFiniteDay`) — canonical discrete half-open `[Lower, Upper)` day interval with PostgreSQL operator methods (`ContainsPoint`, `ContainsRange`, `ContainedBy`, `Overlaps`, `Adjacent`, `StrictlyLeft`, `StrictlyRight`, `DoesNotExtendLeftOf`, `DoesNotExtendRightOf`, `Intersect`, `Span`, `Union`, `Canonical`, `IsEmpty`, `LowerInf`, `UpperInf`, `String`).
- `DaysFromDate`, `DateFromDays`, `ParseDate`, `FormatDateAppend`, `FormatAppend`, `SIMDBackend`.
- `RangeIndex` (`NewRangeIndex`, `NewRangeIndexWithCapacity`, `OpenRangeIndex`, `ReadRangeIndex`) — global unpartitioned SIMD-accelerated SoA block-max `DATERANGE` GiST index (`Insert`, `Update`, `Delete`, `Get`, `Contains`, `Len`, `Compact`, `LookupPointInto`, `LookupOverlapInto`, `LookupContainsRangeInto`, `LookupContainedByInto`, `LookupAdjacentInto`, `WriteTo`, `SaveToFile`, `Save`).
- `PartitionedRangeIndex` (`NewPartitionedRangeIndex`, `NewPartitionedRangeIndexWithCapacity`, `OpenPartitionedRangeIndex`, `ReadPartitionedRangeIndex`) — partitioned bi-temporal `btree_gist` index enforcing `EXCLUDE USING gist (partition_key WITH =, valid_range WITH &&)` (`CheckExclude`, `Insert`, `InsertChecked`, `UpsertChecked`, `Update`, `Delete`, `Get`, `Len`, `PartitionCount`, `Compact`, `LookupPointInto`, `LookupOverlapInto`, `LookupContainsRangeInto`, `LookupContainedByInto`, `LookupAdjacentInto`, `WriteTo`, `SaveToFile`, `Save`).
- `ExclusionViolationError` (`SQLStateExclusionViolation` = `"23P01"`), `Verify`, `VerifyFile`, and sentinel errors (`ErrInvalidDateRange`, `ErrInvalidDate`, `ErrInvertedRange`, `ErrDateOutOfRange`, `ErrNonContiguousUnion`, `ErrDuplicateDocID`, `ErrNotFound`, `ErrCorruptFile`, `ErrUnsupportedVer`, `ErrWrongIndexKind`).

## Package `index` (`github.com/thesyncim/vibedb-corpus/index`)

- `ART` (`NewART`) — adaptive radix tree with SWAR node search and zero-allocation warm operations (`ErrARTOverflow`).
- `BinaryFuse8` / `BinaryFuse16` (`BuildBinaryFuse8`, `OpenBinaryFuse8`, `BuildBinaryFuse16`, `OpenBinaryFuse16`, `BinaryFuseScratch`) — static probabilistic membership filters with CRC32C-verified wire codecs.
- `EliasFano` (`BuildEliasFano`, `UnmarshalEliasFano`, `IntersectInto`) — monotone sequence encoding with fast rank/select and multi-list intersection.
- `LearnedCDF` (`BuildLearnedCDF`, `BuildLearnedCDFInt64`, `OpenLCI1`, `Int64ToOrderKey`, `OrderKeyToInt64`) — `LCI1` piecewise-linear learned range predictor with fail-closed serialization.
- `TrigramIndex` (`BuildTrigramIndex`, `OpenTRG1`, `TrigramScratch`, `ErrTrigramCorrupt`) — `TRG1` roaring-backed substring trigram index built on `vibekit/bitmap`.

## Package `postings` (`github.com/thesyncim/vibedb-corpus/postings`)

- `RoaringView` / `RoaringScratch` / `RoaringKind` (`BuildVRP1Into`, `EmptyVRP1Into`, `OpenVRP1Into`, `ErrVRP1Corrupt`) — zero-copy, fail-closed `VRP1` hybrid Array/Bitmap/Run/Elias-Fano posting list format with Castagnoli CRC32C verification.
- SIMD set algebra: `CountAnd`, `AndInto`, `OrInto`, `AndNotInto`, `IntersectManyInto`, `UnionManyInto`.
- `BSIView` / `BSIScratch` (`BuildBSIInto`, `OpenBSIInto`, `ErrBSI1Corrupt`) — `BSI1` bit-sliced integer index supporting range, equality, OLAP aggregates, and top-K (`BSITopKEntry`, `BSITopKScratch`).
- `DictBSIView` / `DictBSIScratch` (`BuildDictBSIInto`, `BuildDictBSIFromStringsInto`, `OpenVBD1Into`, `DefaultDictBSIMaxCard`, `ErrVBD1Corrupt`, `ErrVBD1HighCard`) — `VBD1` dictionary-encoded string BSI with `FilterIDsWithExceptionsInto` for zero-alloc override-patched predicates.
- Compound predicates: `CompoundDictOp`, `CompoundDictPred`, `CompoundIntPred`, `CompoundCountSum`, `CompoundCountDistinct`.

## Package `zonemap` (`github.com/thesyncim/vibedb-corpus/zonemap`)

- `LeafZone` / `LeafZoneBuilder` / `LeafZoneKind` (`LeafZoneSize` = 24, `LeafZoneFlagPresent`, `DecodeLeafZone`) — fixed 24-byte min/max/64-bit Bloom zone summaries for integer and byte-prefix columns.
- `UnifiedIntegerOrder` (`UnifiedIntegerLess`, `UnifiedIntegerLessEqual`, `UnifiedIntegerGreater`, `UnifiedIntegerGreaterEqual`) — ordered signed-integer predicate enum.
- Batch SIMD filtering: `FilterLeafZonesIntRange`, `FilterLeafZonesIntEq` (`amd64`/`arm64` + scalar fallback).
- `LeafZoneTable` / `LeafZoneColSpec` (`NewLeafZoneTable`, `DecodeVZM1Into`, `ErrLeafZoneCorrupt`) — `VZM1` columnar zone-map table.
- Boolean expression pruning: `LeafZonePruner`, `LeafZoneExpr`, `LeafZoneOp`, `ZoneAnd`, `ZoneOr`, `ZoneIntEq`, `ZoneIntBetween`, `ZoneIntRange`, `ZoneIntLt`, `ZoneIntLe`, `ZoneIntGt`, `ZoneIntGe`, `ZoneIntIn`, `ZoneBytesEq`, `ZoneBytesRange`, `ZoneBytesIn`, `ZoneIsNull`, `ZoneNotNull`.

## Package `smartskip` (`github.com/thesyncim/vibedb-corpus/smartskip`)

- `VSK1Builder` / `VSK1View` / `VSK1Config` / `VSK1LeafInput` / `VSK1ColInput` / `VSK1FilterKind` (`NewVSK1Builder`, `OpenVSK1ZeroCopy`, `VSK1FlagHilbert`, `VSK1ColHasNull`, `ErrVSK1Corrupt`) — `VSK1` multi-column smart skip index using Morton/Hilbert curves and per-column filters.
- Token/trigram skip filters: `VSK1TokenScratch`, `VSK1TokenTrigramView`, `VSK1TokenMinLen`, `VTT1HeaderLen`, `EncodeTokenTrigramFilterInto`, `DecodeTokenTrigramFilter`, `TextHasFoldToASCII`, `AppendValueTokenHashes`, `AppendValueTrigramHashes`, `BuildFuse8Filter`, `FinalizeVTT1Header`, `TokenTrigramMayContainTokens`, `TokenTrigramMayContainTrigrams`, `TokenTrigramMayContainLike`.
