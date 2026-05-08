package phase2

import (
	"github.com/Luo-Studio/autog/internal/graph"
	"github.com/Luo-Studio/autog/internal/ns"
)

func execNetworkSimplex(g *graph.DGraph, params graph.Params) {
	new(ns.Processor).Exec(g, params)
}
