package main

import (
	"testing"
)

// TestGenerateRandomElements тестирует функцию generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{
			name:    "Нулевой размер - должен вернуть пустой слайс",
			size:    0,
			wantLen: 0,
		},
		{
			name:    "Положительный размер - 100 элементов",
			size:    100,
			wantLen: 100,
		},
		{
			name:    "Положительный размер - 1 элемент",
			size:    1,
			wantLen: 1,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.wantLen {
				t.Errorf("generateRandomElements(%d) вернул слайс длины %d, ожидалось %d", 
					tt.size, len(got), tt.wantLen)
			}
		})
	}
}

// TestMaximum тестирует функцию maximum с разными случаями
func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "Слайс с одним элементом",
			data: []int{1},
			want: 1,
		},
		{
			name: "Слайс с двумя элементами (возрастание)",
			data: []int{1, 2},
			want: 2,
		},
		{
			name: "Слайс с двумя элементами (убывание)",
			data: []int{2, 1},
			want: 2,
		},
		{
			name: "Слайс с несколькими элементами",
			data: []int{1, 3, 9, 8, 7},
			want: 9,
		},
		{
			name: "Слайс с отрицательными числами",
			data: []int{-9, -4, -8, -1},
			want: -1,
		},
		{
			name: "Слайс с одинаковыми числами",
			data: []int{5, 5, 5, 5},
			want: 5,
		},
		{
			name: "Максимум в начале",
			data: []int{100, 50, 25, 10},
			want: 100,
		},
		{
			name: "Максимум в конце",
			data: []int{10, 25, 50, 100},
			want: 100,
		},
		{
			name: "Слайс с нулями",
			data: []int{0, 0, 1, 0},
			want: 1,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum(%v) = %d, ожидалось %d", tt.data, got, tt.want)
			}
		})
	}
}

// TestMaximumEmptySlice тестирует maximum на пустом слайсе
func TestMaximumEmptySlice(t *testing.T) {
	result := maximum([]int{})
	if result != 0 {
		t.Errorf("maximum([]int{}) = %d, ожидалось 0", result)
	}
}

// TestMaxChunks тестирует функцию maxChunks
func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "Слайс меньше количества частей",
			data: []int{1, 3, 2},
			want: 3,
		},
		{
			name: "Слайс равен количеству частей",
			data: []int{5, 2, 9, 1, 7, 8, 4, 3},
			want: 9,
		},
		{
			name: "Слайс больше количества частей",
			data: []int{5, 3, 9, 1, 7, 11, 4, 6, 8, 10, 2, 15, 12, 14, 13},
			want: 15,
		},
		{
			name: "С одним элементом",
			data: []int{1},
			want: 1,
		},
		{
			name: "С отрицательными числами",
			data: []int{-10, -20, -5, -30, -15, -25, -1, -8},
			want: -1,
		},
		{
			name: "Все числа одинаковые",
			data: []int{5, 5, 5, 5, 5, 5, 5, 5, 5, 5},
			want: 5,
		},
		{
			name: "Максимум в последней части",
			data: []int{1, 2, 3, 4, 5, 6, 7, 100, 1, 2, 3, 4, 5, 6, 7, 8},
			want: 100,
		},
		{
			name: "Максимум в первой части",
			data: []int{100, 1, 2, 3, 4, 5, 6, 7, 1, 2, 3, 4, 5, 6, 7, 8},
			want: 100,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			if got != tt.want {
				t.Errorf("maxChunks(%v) = %d, ожидалось %d", tt.data, got, tt.want)
			}
		})
	}
}

// TestMaxChunksEmptySlice тестирует maxChunks на пустом слайсе
func TestMaxChunksEmptySlice(t *testing.T) {
	result := maxChunks([]int{})
	if result != 0 {
		t.Errorf("maxChunks([]int{}) = %d, ожидалось 0", result)
	}
}