package main

// Box — обобщённый контейнер для хранения значения любого типа.
type Box[T any] struct {
	value T
}

// NewBox создаёт новый контейнер.
func NewBox[T any](value T) Box[T] {
	return Box[T]{value: value}
}

// Get возвращает значение контейнера.
func (b Box[T]) Get() T {
	return b.value
}

// Set изменяет значение контейнера.
func (b *Box[T]) Set(value T) {
	b.value = value
}

// Map применяет функцию к значению и возвращает новый Box.
func Map[T any, U any](b Box[T], fn func(T) U) Box[U] {
	return NewBox(fn(b.value))
}
