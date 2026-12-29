package corpus_test

import (
	"fmt"

	corpus "github.com/thesyncim/vibedb-corpus"
	"github.com/thesyncim/vibegraph/graph"
)

func ExampleEngine() {
	type doc struct {
		id    uint64
		text  string
		cites []uint64
	}

	build := func(gen uint64, docs []doc) (*corpus.Snapshot, map[uint64]graph.NodeID) {
		gb := graph.NewMemoryBuilder(gen)
		nodes := make(map[uint64]graph.NodeID, len(docs))
		for _, d := range docs {
			n, err := gb.AddNode(graph.NodeMeta{KeyHash: d.id, Kind: 1, ToDay: graph.UnknownDay})
			if err != nil {
				panic(err)
			}
			nodes[d.id] = n
		}
		for _, d := range docs {
			for _, cited := range d.cites {
				edge := graph.Edge{Target: nodes[cited], Span: graph.InvalidSpanID, Type: 1, Confidence: 255}
				if err := gb.AddEdge(nodes[d.id], edge); err != nil {
					panic(err)
				}
			}
		}
		g, err := gb.Build()
		if err != nil {
			panic(err)
		}

		b, err := corpus.NewBuilder(corpus.BuildOptions{
			Generation: gen,
			Text:       &corpus.TextOptions{},
		})
		if err != nil {
			panic(err)
		}
		for _, d := range docs {
			if err := b.Add(corpus.Document{ID: d.id, Text: d.text}); err != nil {
				panic(err)
			}
		}
		if err := b.SetGraph(g); err != nil {
			panic(err)
		}
		snap, err := b.Build()
		if err != nil {
			panic(err)
		}
		return snap, nodes
	}

	docs5 := []doc{
		{id: 101, text: "tenant eviction notice period", cites: []uint64{102, 103}},
		{id: 102, text: "notice period for commercial leases"},
		{id: 103, text: "eviction during winter months", cites: []uint64{102}},
	}
	snap5, nodes5 := build(5, docs5)

	engine, err := corpus.NewEngine(snap5, corpus.EngineOptions{})
	if err != nil {
		panic(err)
	}
	defer engine.Close()

	// Pin generation 5 while a writer publishes generation 6 concurrently.
	s, err := engine.Acquire()
	if err != nil {
		panic(err)
	}
	defer s.Release()

	hits, err := s.Search(&corpus.Query{Text: "eviction", TopK: 10})
	if err != nil {
		panic(err)
	}

	snap6, _ := build(6, append([]doc{{id: 100, text: "eviction appeal"}}, docs5...))
	if err := engine.Publish(snap6); err != nil {
		panic(err)
	}
	live, _ := engine.Generation()
	fmt.Printf("live=%d pinned=%d\n", live, s.Generation())

	docFor := make(map[graph.NodeID]uint64, len(nodes5))
	for id, n := range nodes5 {
		docFor[n] = id
	}
	view := s.Graph()
	var edges []graph.Edge
	for _, h := range hits {
		edges = view.OutEdgesInto(nodes5[h.DocID], graph.EdgeFilter{}, edges[:0])
		fmt.Printf("doc=%d out=%d\n", h.DocID, len(edges))
	}

	// Output:
	// live=6 pinned=5
	// doc=101 out=2
	// doc=103 out=1
}
