package crawler

type FrontierQueue struct {
	queue   []string
	maxSize int
}

func NewFrontierQueue(size int) *FrontierQueue {
	return &FrontierQueue{
		queue:   []string{},
		maxSize: size,
	}
}
func (q *FrontierQueue) Enqueue(url string) {
	if len(q.queue) < q.maxSize {
		q.queue = append(q.queue, url)
	}
}

func (q *FrontierQueue) Dequeue() string {
	if len(q.queue) == 0 {
		return ""
	}
	url := q.queue[0]
	q.queue = q.queue[1:]
	return url
}

func (q *FrontierQueue) IsEmpty() bool {
	return len(q.queue) == 0
}
