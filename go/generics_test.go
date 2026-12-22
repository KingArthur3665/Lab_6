package main

import (
	"reflect"
	"testing"
)

func TestFirst(t *testing.T) {
	tests := []struct {
		name  string
		items []string
		want  string
		ok    bool
	}{
		{"непустой список", []string{"Артур", "Иван"}, "Артур", true},
		{"пустой список", []string{}, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := First(tt.items)

			if got != tt.want || ok != tt.ok {
				t.Errorf("First() = %v, %v; ожидалось %v, %v",
					got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestFilter(t *testing.T) {
	prices := []int{75000, 50000, 120000, 30000}

	got := Filter(prices, func(price int) bool {
		return price >= 75000
	})

	want := []int{75000, 120000}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Filter() = %v, ожидалось %v", got, want)
	}
}

func TestReduce(t *testing.T) {
	prices := []int{75000, 50000, 30000}

	total := Reduce(prices, 0, func(sum, price int) int {
		return sum + price
	})

	if total != 155000 {
		t.Errorf("Reduce() = %d, ожидалось 155000", total)
	}
}

func TestReduceEmpty(t *testing.T) {
	result := Reduce([]int{}, 100, func(sum, value int) int {
		return sum + value
	})

	if result != 100 {
		t.Errorf("Reduce() = %d, ожидалось 100", result)
	}
}
