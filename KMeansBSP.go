package main

import (
	"math"
	"sync"
)

type LocalAccum struct {
	Sum   []float64 // K * Dim
	Count []int     // K
}

type parCentroids struct {
	Data      []float64 // K * Dim
	K         int
	Dim       int
	Local     []*LocalAccum // one entry per thread
	NumThread int
}

type Barrier struct {
	mutex sync.Mutex
	cond  *sync.Cond
	wg    sync.WaitGroup
	total int
}

func parNewCentroids(k int, numThread int, data *Dataset) *parCentroids {
	dim := data.Dim
	c := &parCentroids{
		Data:      make([]float64, k*dim),
		K:         k,
		Dim:       dim,
		NumThread: numThread,
		Local:     make([]*LocalAccum, numThread),
	}

	for t := 0; t < numThread; t++ {
		c.Local[t] = &LocalAccum{
			Sum:   make([]float64, k*dim),
			Count: make([]int, k),
		}
	}

	for i := 0; i < k; i++ {
		base := i * data.Dim
		p := i * data.Dim
		for j := 0; j < data.Dim; j++ {
			c.Data[base+j] = data.Points[p+j]
		}
	}
	return c
}

func parAssignPoint(data *Dataset, pointIndex int, centroids *parCentroids, threadNum int) {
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
	centroids.Local[threadNum].Count[closestIndex]++
	for j := 0; j < data.Dim; j++ {
		centroids.Local[threadNum].Sum[data.Dim*closestIndex+j] += data.Points[pointStart+j]
	}
}

func BSPworker(threadNum int, start int, end int, data *Dataset, centroids *parCentroids, barrier *Barrier) {
	for {
		for i := start; i < end; i++ {
			parAssignPoint(data, i, centroids, threadNum)
		}
		barrier.mutex.Lock()
		barrier.wg.Done()
		barrier.cond.Wait() // wait for reduction
		barrier.mutex.Unlock()
	}
}

func KMeansBSP(k int, data *Dataset, numThread int) *parCentroids {
	centroids := parNewCentroids(k, numThread, data)
	converged := false
	epsilon := 1e-6
	dim := data.Dim
	b := &Barrier{total: numThread}
	b.cond = sync.NewCond(&b.mutex)

	// global accumulators
	sum := make([]float64, k*dim)
	count := make([]int, k)

	chunk := (data.N + numThread - 1) / numThread
	b.wg.Add(numThread)
	for t := 0; t < numThread; t++ {
		start := t * chunk
		end := (t + 1) * chunk
		if end > data.N {
			end = data.N
		}
		if start >= end {
			continue
		}
		threadNum := t
		go BSPworker(threadNum, start, end, data, centroids, b)
	}

	for !converged {
		b.wg.Wait()

		// reduce local accumulators into global sum/count
		for t := 0; t < numThread; t++ {
			for i := 0; i < k*dim; i++ {
				sum[i] += centroids.Local[t].Sum[i]
			}
			for i := 0; i < k; i++ {
				count[i] += centroids.Local[t].Count[i]
			}
		}

		// update centroids and check convergence
		converged = true
		for i := 0; i < k*dim; i++ {
			old := centroids.Data[i]
			cluster := i / dim
			if count[cluster] != 0 {
				centroids.Data[i] = sum[i] / float64(count[cluster])
			}
			if math.Abs(centroids.Data[i]-old) > epsilon {
				converged = false
			}
			sum[i] = 0
		}
		for i := 0; i < k; i++ {
			count[i] = 0
		}

		// reset local accumulators
		for t := 0; t < numThread; t++ {
			for i := 0; i < k*dim; i++ {
				centroids.Local[t].Sum[i] = 0
			}
			for i := 0; i < k; i++ {
				centroids.Local[t].Count[i] = 0
			}
		}
		b.wg.Add(numThread)
		b.mutex.Lock()
		b.cond.Broadcast()
		b.mutex.Unlock()
	}

	return centroids
}
