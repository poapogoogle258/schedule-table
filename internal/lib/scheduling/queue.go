package scheduling

type Queue interface {
	Next() int
	Size() int
	SkipTo(i int)
	Reset()
}

type queue struct {
	index int
	size  int
}

func (q *queue) Next() int {
	q.index = (q.index + 1) % q.size
	return q.index
}

func (q *queue) SkipTo(i int) {
	q.index = i % q.size
}

func (q *queue) Reset() {
	q.index = -1
}

func (q *queue) Size() int {
	return q.size
}

func NewQueue(size int) Queue {
	return &queue{
		index: -1,
		size:  size,
	}
}
