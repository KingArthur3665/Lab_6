package main

// First возвращает первый элемент среза.
// Если срез пустой, возвращает нулевое значение и false.
func First[T any](items []T) (T, bool) {
	if len(items) == 0 {
		var zero T
		return zero, false
	}

	return items[0], true
}

// Filter возвращает элементы, прошедшие проверку.
func Filter[T any](items []T, predicate func(T) bool) []T {
	result := make([]T, 0)

	for _, item := range items {
		if predicate(item) {
			result = append(result, item)
		}
	}

	return result
}

// Reduce объединяет элементы среза в одно значение.
func Reduce[T any, U any](
	items []T,
	initial U,
	fn func(U, T) U,
) U {
	result := initial

	for _, item := range items {
		result = fn(result, item)
	}

	return result
}
