package stream

// інтерфейс Displayable має бути тут, бо його використовують усі
type Displayable interface {
	Display() string
}

type Stream[T Displayable] struct {
	Data []T
}

func NewStream[T Displayable](items []T) Stream[T] {
	return Stream[T]{Data: items}
}

func (s Stream[T]) ToSlice() []T {
	return s.Data
}

func (s Stream[T]) Filter(pred func(T) bool) Stream[T] {
	var result []T
	for _, v := range s.Data {
		if pred(v) {
			result = append(result, v)
		}
	}
	return NewStream(result)
}

func (s Stream[T]) Map(mapper func(T) T) Stream[T] {
	var result []T
	for _, v := range s.Data {
		result = append(result, mapper(v))
	}
	return NewStream(result)
}

func (s Stream[T]) Max(cmp func(T, T) bool) *T {
	if len(s.Data) == 0 {
		return nil
	}
	best := s.Data[0]
	for _, v := range s.Data[1:] {
		if cmp(v, best) {
			best = v
		}
	}
	return &best
}

func (s Stream[T]) Reduce(reducer func(int, T) int, init int) int {
	acc := init
	for _, v := range s.Data {
		acc = reducer(acc, v)
	}
	return acc
}

func (s Stream[T]) Distinct() Stream[T] {
	seen := make(map[string]struct{})
	var result []T
	for _, v := range s.Data {
		key := v.Display()
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			result = append(result, v)
		}
	}
	return NewStream(result)
}

func (s Stream[T]) ForEach(action func(T)) {
	for _, v := range s.Data {
		action(v)
	}
}
