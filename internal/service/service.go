package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(input string) (string, error) {
	cleaned := strings.TrimSpace(input)
	if cleaned == "" {
		return "", errors.New("empty string provided")
	}

	if strings.Trim(cleaned, ".- \n\r\t") == "" {
		return morse.ToText(cleaned), nil
	}

	return morse.ToMorse(cleaned), nil
}
