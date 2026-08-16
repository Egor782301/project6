package service

import (
	"errors"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Detect(text string) (string, error) {

	if text == "" {
		return "", errors.New("Пустая строка")
	}

	detector := true
	for _, i := range text {
		if i != '.' && i != '-' && i != ' ' && i != '\n' {
			detector = false
			break
		}
	}

	var result string

	if detector {
		result = morse.ToText(text)

		if result == "" {
			return "", errors.New("ошибка конвертации Морзе")
		}
		return result, nil
	}

	result = morse.ToMorse(text)

	if result == "" {
		return "", errors.New("ошибка конвертации текста")
	}
	return result, nil

}
