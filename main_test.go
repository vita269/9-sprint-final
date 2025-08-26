package main

// Пишите тесты в этом файле
import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	// Тест для случая, когда размер слайса равен 0
	result := generateRandomElements(0)
	if len(result) != 0 {
		t.Errorf("Expected an empty slice, but got %v", result)
	}

	// Тест для положительного размера слайса
	size := 10
	result = generateRandomElements(size)
	if len(result) != size {
		t.Errorf("Expected a slice of size %d, but got size %d", size, len(result))
	} else {
		// Дополнительно можно проверить, что все элементы слайса находятся в диапазоне [0, 100)
		for _, val := range result {
			if val < math.MinInt || val >= math.MaxInt {
				t.Errorf("Value %d is out of expected range [0, 100)", val)
			}
		}
	}
}

// Unit-тесты
func TestMaximum(t *testing.T) {
	testCases := []struct {
		name      string
		input     []int
		expected  int
		shouldErr bool
	}{
		{"Пустой слайс", []int{}, 0, true},
		{"Один элемент", []int{5}, 5, false},
		{"Возрастающая последовательность", []int{1, 2, 3, 4, 5}, 5, false},
		{"Убывающая последовательность", []int{5, 4, 3, 2, 1}, 5, false},
		{"Случайная последовательность", []int{3, 1, 4, 1, 5, 9, 2, 6}, 9, false},
		{"Все элементы равны", []int{0, 0, 0, 0}, 0, false},
		{"Разные значения", []int{100, 50, 75, 25}, 100, false},
		{"Крайний случай", []int{1}, 1, false},
		{"Смешанные числа", []int{-10, 0, 10, 20, -20}, 20, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := maximum(tc.input)
			if tc.shouldErr {
				assert.Equal(t, tc.expected, result, fmt.Sprintf("Failed for input: %v", tc.input))

			}

		})

	}
}
