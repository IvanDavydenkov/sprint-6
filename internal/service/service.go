package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorse(s string) (bool, error) {
	if len(s) == 0 {
		return false, errors.New("Empty string")
	}
	parts := strings.Split(s, "")

	for _, part := range parts {
		if part == " " || part == "-" || part == "." {
			continue
		}
		return false, nil
	}
	return true, nil

}

func FormatMorse(s string) (string, error) {
	s = strings.TrimSpace(s)
	flag, err := isMorse(s)
	if err != nil {
		return "", err
	}
	if flag {
		return morse.ToText(s), nil
	}
	return morse.ToMorse(s), nil
}
