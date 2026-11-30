package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	for _, tc := range []struct {
		size    int
		wantLen int
	}{{-1, 0}, {0, 0}, {1, 1}, {100, 100}} {
		numbers := generateRandomElements(tc.size)
		if len(numbers) != tc.wantLen {
			t.Errorf("size %d: got length %d, want %d", tc.size, len(numbers), tc.wantLen)
		}
		for i, number := range numbers {
			if number <= 0 {
				t.Errorf("size %d: numbers[%d] = %d, want a positive number", tc.size, i, number)
			}
		}
	}
}

func TestMaximum(t *testing.T) {
	for _, tc := range []struct {
		name    string
		numbers []int
		want    int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"single", []int{42}, 42},
		{"first", []int{9, 3, 1}, 9},
		{"all negative", []int{-5, -2, -4}, -2},
		{"repeated maximum", []int{1, 8, 3, 2, 8, 7, 4, 5}, 8},
		{"maximum in remainder", []int{1, 3, 2, 4, 6, 5, 8, 7, 99}, 99},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := maximum(tc.numbers); got != tc.want {
				t.Errorf("maximum() = %d, want %d", got, tc.want)
			}
			if got := maxChunks(tc.numbers); got != tc.want {
				t.Errorf("maxChunks() = %d, want %d", got, tc.want)
			}
		})
	}
}
