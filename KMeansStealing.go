package main

import (
	"math"
	"sync"
)

func stealWorker(threadNum int, data *Dataset, centroids *parCentroids, barrier *Barrier, queues []*Queue) {
	for { // Super step
		for {
			// try own queue
			task := popQ(queues[threadNum])
			if task != nil {
				for i := task.Start; i < task.End; i++ {
					parAssignPoint(data, i, centroids, threadNum)
				}
				continue
			}

			// try to steal
			stolen := false
			for t := 0; t < len(queues); t++ {
				if t == threadNum {
					continue
				}
				task = popQ(queues[t])
				if task != nil {
					for i := task.Start; i < task.End; i++ {
						parAssignPoint(data, i, centroids, threadNum)
					}
					stolen = true
					break
				}
			}

			if !stolen {
				break // no work anywhere
			}
		}
		barrier.mutex.Lock()
		barrier.wg.Done()
		barrier.cond.Wait() // wait for reduction
		barrier.mutex.Unlock()
	}
}

func KMeansSteal(k int, data *Dataset, numThread int, taskSize int) *parCentroids {
	centroids := parNewCentroids(k, numThread, data)
	converged := false
	epsilon := 1e-6
	dim := data.Dim
	b := &Barrier{total: numThread}
	b.cond = sync.NewCond(&b.mutex)

	// global accumulators
	sum := make([]float64, k*dim)
	count := make([]int, k)

	numTasks := (data.N + taskSize - 1) / taskSize
	if numTasks < numThread { // To avoid wacky behavior
		numThread = numTasks
	}
	tasksPerThread := (numTasks + numThread - 1) / numThread
	queues := make([]*Queue, numThread)
	b.wg.Add(numThread)

	idx := 0
	for t := 0; t < numThread && idx < numTasks; t++ {
		queues[t] = newQueue(tasksPerThread)
		for i := 0; i < tasksPerThread; i++ {
			start := idx * taskSize
			end := start + taskSize
			if end > data.N {
				end = data.N
			}
			appendQ(start, end, queues[t])
			idx++
		}
		threadNum := t
		go stealWorker(threadNum, data, centroids, b, queues)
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

		// reset queues
		for t := 0; t < numThread; t++ {
			queues[t].left = 0
		}

		b.wg.Add(numThread)
		b.mutex.Lock()
		b.cond.Broadcast()
		b.mutex.Unlock()
	}

	return centroids
}
