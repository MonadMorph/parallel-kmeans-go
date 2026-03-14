package main

import (
	"math/rand"
)

func MakeClusteredDataset(N int, Dim int, K int, spread float64) *Dataset {
	pts := make([]float64, N*Dim)
	rand.Seed(42) // This is important, since convergence time varies greatly

	// true underlying centroids
	centers := make([]float64, K*Dim)
	for c := 0; c < K; c++ {
		for d := 0; d < Dim; d++ {
			centers[c*Dim+d] = rand.Float64()*50 - 25 // well-separated centers
		}
		// fmt.Println("center", c, ":", centers[c*Dim:(c+1)*Dim])
	}

	for i := 0; i < N; i++ {
		// pick which cluster this point belongs to
		c := rand.Intn(K)
		pBase := i * Dim
		cBase := c * Dim

		// sample from a tight cluster around the true centroid
		for d := 0; d < Dim; d++ {
			pts[pBase+d] = centers[cBase+d] + rand.NormFloat64()*spread
		}
	}

	return &Dataset{
		Points: pts,
		N:      N,
		Dim:    Dim,
	}
}
