package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	mode := os.Args[1]
	K := 5
	points := 200000
	dim := 10

	data := MakeClusteredDataset(points, dim, K, 5)
	start := time.Now()

	if mode == "seq" {
		centroids := KMeansSeq(5, data)
		elapsed := time.Since(start)
		fmt.Printf(
			"mode=seq threads=1 points=%d dim=%d K=%d runtime_ms=%d\n",
			points,
			dim,
			K,
			elapsed.Milliseconds(),
		)
		for c := 0; c < centroids.K; c++ {
			// fmt.Println("center", c, ":", centroids.Data[c*centroids.Dim:(c+1)*centroids.Dim])
		}
		return
	}

	numThreads, _ := strconv.Atoi(os.Args[2])
	var centroids *parCentroids
	if mode == "bsp" { // I know copying all these are off, but these centroids are different structures :(
		centroids = KMeansBSP(K, data, numThreads)
	} else if mode == "steal" {
		centroids = KMeansSteal(K, data, numThreads, 1000)
	}
	elapsed := time.Since(start)
	fmt.Printf(
		"mode=%s threads=%d points=%d dim=%d K=%d runtime_ms=%d\n",
		mode,
		numThreads,
		points,
		dim,
		K,
		elapsed.Milliseconds(),
	)
	for c := 0; c < centroids.K; c++ {
		// fmt.Println("center", c, ":", centroids.Data[c*centroids.Dim:(c+1)*centroids.Dim])
	}
}
