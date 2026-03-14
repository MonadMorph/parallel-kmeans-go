package main

import "sync/atomic"

type Task struct {
	Start int
	End   int
	Count int
}

type Queue struct {
	Queue    []*Task
	left     int32
	right    int32
	capacity int
}

func newQueue(length int) *Queue {
	slice := make([]*Task, length)
	queue := &Queue{Queue: slice, left: 0, right: 0, capacity: length}
	return queue
}

func appendQ(start int, end int, q *Queue) {
	task := &Task{Start: start, End: end, Count: end - start}
	q.Queue[q.right] = task
	q.right++
}

func popQ(q *Queue) *Task {
	new := atomic.AddInt32(&q.left, 1)
	r := atomic.LoadInt32(&q.right)
	if new > r {
		return nil
	}
	return q.Queue[new-1]
}
