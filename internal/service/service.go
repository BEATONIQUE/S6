package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func AnalyzeAndConvert(input string) (string, error) {
	if len(input) == 0 {
		return "", errors.New("received empty string")
	}

	isText := strings.ContainsAny(input, "0123456789АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯабвгдеёжзийклмнопрстуфхцчшщъыьэюяABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz!@#$%^&*()")

	if isText {
		return morse.ToMorse(input), nil
	}
	return morse.ToText(input), nil
}
