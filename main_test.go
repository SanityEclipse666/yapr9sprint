package main

// Пишите тесты в этом файле
import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{
			name:     "Генерация 100 элементов",
			size:     100,
			expected: 100,
		},
		{
			name:     "Генерация 0 элементов",
			size:     0,
			expected: 0,
		},
		{
			name:     "Генерация отрицательного количества",
			size:     -10,
			expected: 0,
		},
		{
			name:     "Генерация 1 элемента",
			size:     1,
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if len(result) != tt.expected {
				t.Errorf("generateRandomElements(%d) вернул слайс длиной %d, ожидалось %d",
					tt.size, len(result), tt.expected)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "Обычный слайс",
			data:     []int{1, 5, 3, 9, 2},
			expected: 9,
		},
		{
			name:     "Пустой слайс",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "Один элемент",
			data:     []int{42},
			expected: 42,
		},
		{
			name:     "Все элементы одинаковые",
			data:     []int{5, 5, 5, 5},
			expected: 5,
		},
		{
			name:     "Максимум в начале",
			data:     []int{100, 50, 25, 10},
			expected: 100,
		},
		{
			name:     "Максимум в конце",
			data:     []int{10, 25, 50, 100},
			expected: 100,
		},
		{
			name:     "Отрицательные числа",
			data:     []int{-5, -1, -10, -3},
			expected: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			if result != tt.expected {
				t.Errorf("maximum(%v) = %d, ожидалось %d", tt.data, result, tt.expected)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "Обычный слайс",
			data:     []int{1, 5, 3, 9, 2, 7, 4, 8, 6, 10},
			expected: 10,
		},
		{
			name:     "Пустой слайс",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "Один элемент",
			data:     []int{42},
			expected: 42,
		},
		{
			name:     "Большой слайс",
			data:     generateRandomElements(1000),
			expected: maximum(generateRandomElements(1000)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)

			if tt.name == "Большой слайс" {
				expected := maximum(tt.data)
				if result != expected {
					t.Errorf("maxChunks() = %d, ожидалось %d", result, expected)
				}
			} else {
				if result != tt.expected {
					t.Errorf("maxChunks(%v) = %d, ожидалось %d", tt.data, result, tt.expected)
				}
			}
		})
	}
}
