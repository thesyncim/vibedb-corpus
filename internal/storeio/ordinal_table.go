package storeio

// OrdinalMeta describes a dense ordinal space for a sealed sidecar.
type OrdinalMeta struct {
	Generation uint64
	Count      uint32
	TierACount uint32
}
