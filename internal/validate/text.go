package validate

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"org-structure-api/internal/domain"
)

const (
	minNameLen = 1
	maxNameLen = 200
)

// NormalizeDepartmentName убирает пробелы по краям как в ТЗ.
func NormalizeDepartmentName(name string) string {
	return strings.TrimSpace(name)
}

// ValidateNonEmptyLimitedString длина в рунах от 1 до 200 после опционального trim.
func ValidateNonEmptyLimitedString(label, value string, trim bool) (string, error) {
	if trim {
		value = strings.TrimSpace(value)
	}
	if value == "" {
		return "", fmt.Errorf("%w: %s не может быть пустым", domain.ErrValidation, label)
	}
	runes := utf8.RuneCountInString(value)
	if runes < minNameLen || runes > maxNameLen {
		return "", fmt.Errorf("%w: %s должен быть длиной от %d до %d символов", domain.ErrValidation, label, minNameLen, maxNameLen)
	}
	return value, nil
}
