package main

import (
	"fmt"
	"io"
	"os"
)

// processFile открывает и обрабатывает файл.
// Ошибки оборачиваются с помощью %w.
// Файл гарантированно закрывается через defer.
func processFile(path string) (err error) {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("ошибка открытия файла %s: %w", path, err)
	}

	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("ошибка закрытия файла: %w", closeErr)
		}
	}()

	// Читаем содержимое файла.
	_, err = io.Copy(io.Discard, file)
	if err != nil {
		return fmt.Errorf("ошибка чтения файла %s: %w", path, err)
	}

	return nil
}
