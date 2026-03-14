package main

import (
	"math"
)

type Dataset struct {
	Points []float64 // length = N * Dim, flat slice for memory locality
	N      int
	Dim    int
}

type Centroids struct {
	Data []float64 // length = K * Dim
	K    int
	Dim  int

	count []int     // len K
	sum   []float64 // length = K * Dim
}

func newCentroids(k int, data *Dataset) *Centroids {
	centroids := &Centroids{
		Data:  make([]float64, k*data.Dim),
		K:     k,
		Dim:   data.Dim,
		count: make([]int, k),
		sum:   make([]float64, k*data.Dim),
	}
	for i := 0; i < k; i++ {
		base := i * data.Dim
		p := i * data.Dim
		for j := 0; j < data.Dim; j++ {
			centroids.Data[base+j] = data.Points[p+j]
		}
	}
	return centroids
}

func sqDist(points []float64, pointStart int, centroids []float64, centStart int, dim int) float64 {
	var res float64
	for i := 0; i < dim; i++ {
		res += (points[i+pointStart] - centroids[i+centStart]) * (points[i+pointStart] - centroids[i+centStart])
	}
	return res
}

func assignPoint(data *Dataset, pointIndex int, centroids *Centroids) {
	pointStart := pointIndex * data.Dim
	var closestIndex int
	minSqDist := math.Inf(1)
	for j := 0; j < centroids.K; j++ {
		d := sqDist(data.Points, pointStart, centroids.Data, j*data.Dim, data.Dim)
		if d < minSqDist {
			minSqDist = d
			closestIndex = j
		}
	}
	centroids.count[closestIndex]++
	for j := 0; j < data.Dim; j++ {
		centroids.sum[data.Dim*closestIndex+j] += data.Points[pointStart+j]
	}
}

func KMeansSeq(k int, data *Dataset) *Centroids {
	centroids := newCentroids(k, data)
	converged := false
	epsilon := 1e-6

	for !converged {
		for i := 0; i < data.N; i++ {
			assignPoint(data, i, centroids)
		}

		converged = true
		for i := 0; i < k*data.Dim; i++ {
			old := centroids.Data[i]
			if centroids.count[i/data.Dim] != 0 {
				centroids.Data[i] = centroids.sum[i] / (float64(centroids.count[i/data.Dim]))
			}
			if math.Abs(centroids.Data[i]-old) > epsilon {
				converged = false
			}
			centroids.sum[i] = 0
		}
		for i := 0; i < k; i++ {
			centroids.count[i] = 0
		}
	}

	return centroids
}
