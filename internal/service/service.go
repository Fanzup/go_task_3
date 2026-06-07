package service

import (
	"errors"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func CheckMorze(str string) (string, error) {
	if str == " " || str == "" {
		return "", errors.New("Incorrect string!")
	}

	for _, symbol := range str {
		if symbol != '-' && symbol != '.' && symbol != ' ' {
			return morse.ToMorse(str), nil
		}
	}
	return morse.ToText(str), nil
}
