package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func AutoConvert(input string) (string, error) {
	if input == "" {
		return "", nil
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", nil
	}

	isMorse := true
	for _, r := range trimmed {
		if r != '.' && r != '-' && r != ' ' {
			isMorse = false
			break
		}
	}

	if isMorse {

		result := morse.ToText(trimmed)

		if result == "" && trimmed != "" {
			return "", errors.New("invalid or unsupported Morse code sequence")
		}

		return result, nil
	}

	morseStr := morse.ToMorse(trimmed)

	if morseStr == "" && trimmed != "" {
		return "", errors.New("input contains unsupported characters for Morse encoding")
	}

	return morseStr, nil
}
