package main

// Пишите тесты в этом файле
import "testing"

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
			if val < 0 || val >= 100 {
				t.Errorf("Value %d is out of expected range [0, 100)", val)
			}
		}
	}
}

// Unit-тесты
func TestMaximum(t *testing.T) {
	testCases := []struct {
		input    []int
		expected int
		err      bool
	}{
		{[]int{}, 0, true},                        // Пустой слайс
		{[]int{5}, 5, false},                      // Один элемент
		{[]int{1, 2, 3, 4, 5}, 5, false},          // Возрастающая последовательность
		{[]int{5, 4, 3, 2, 1}, 5, false},          // Убывающая последовательность
		{[]int{3, 1, 4, 1, 5, 9, 2, 6}, 9, false}, // Случайная последовательность
		{[]int{-1, -2, -3, -4, -5}, -1, false},    // Отрицательные числа
		{[]int{0, 0, 0, 0}, 0, false},             // Все элементы равны
		{[]int{100, 50, 75, 25}, 100, false},      // Разные значения
		{[]int{1}, 1, false},                      // Крайний случай: один элемент
	}

	for _, tc := range testCases {
		result, err := Maximum(tc.input)
		if (err != nil) != tc.err {
			t.Errorf("Ожидаемая ошибка: %v, получена: %v", tc.err, err)
			continue
		}
		if result != tc.expected {
			t.Errorf("Для входа %v ожидался результат %d, получен: %d",
				tc.input, tc.expected, result)
		}
	}
}
