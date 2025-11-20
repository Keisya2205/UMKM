package utils

import "errors" // Digunakan untuk FIX UnusedImport

// 8. Error Handling Fungsional (Result / Either Pattern)
type Result[T any] struct {
	Value T
	Err   error
}

func NewSuccess[T any](value T) Result[T] {
	return Result[T]{Value: value, Err: nil}
}

func NewFailure[T any](err error) Result[T] {
	if err == nil {
		err = errors.New("unknown failure") // Menggunakan errors.New() untuk FIX UnusedImport
	}
	var zero T
	return Result[T]{Value: zero, Err: err}
}

// 7. Transformasi Data & 2. Higher-Order Function (Filter Generik)
func Filter[T any](data []T, predicate func(T) bool) []T {
	var filteredData []T
	for _, item := range data {
		if predicate(item) {
			filteredData = append(filteredData, item)
		}
	}
	return filteredData
}

// 7. Transformasi Data & 2. Higher-Order Function (Map Generik)
func Map[T, U any](data []T, transform func(T) U) []U {
	mappedData := make([]U, len(data))
	for i, item := range data {
		mappedData[i] = transform(item)
	}
	return mappedData
}