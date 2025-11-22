package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DetectAndConvert(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("empty input")
	}

	isMorse := func(text string) bool {
		for _, r := range text {
			if r == '.' || r == '-' || r == '/' || r == ' ' || r == '\n' || r == '\r' {
				continue
			}
			return false
		}
		return true
	}

	if isMorse(s) {
		return morse.ToText(s), nil
	}

	return morse.ToMorse(s), nil
}

