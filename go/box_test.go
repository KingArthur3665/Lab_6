package main

import (
	"fmt"
	"testing"
)

func TestBox(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"имя пользователя", "Артур"},
		{"город", "Ставрополь"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			box := NewBox(tt.value)

			if box.Get() != tt.value {
				t.Errorf("Get() = %v, ожидалось %v", box.Get(), tt.value)
			}
		})
	}
}

func TestBoxSet(t *testing.T) {
	box := NewBox(21)
	box.Set(22)

	if box.Get() != 22 {
		t.Errorf("ожидалось 22, получено %d", box.Get())
	}
}

func TestBoxMap(t *testing.T) {
	box := NewBox(75000)
	result := Map(box, func(price int) string {
		return "Цена: " + formatPrice(price) + " руб."
	})

	expected := "Цена: 75000 руб."
	if result.Get() != expected {
		t.Errorf("ожидалось %q, получено %q", expected, result.Get())
	}
}

func formatPrice(price int) string {
	return fmt.Sprintf("%d", price)
}
var benchmarkSink int

//go:noinline
func getBoxValue(box Box[int]) int {
	return box.Get()
}

func BenchmarkBoxGet(b *testing.B) {
	box := NewBox(75000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkSink = getBoxValue(box)
	}
}