package validate

import (
	"fmt"
	"time"

	"org-structure-api/internal/domain"
)

// ParseHiredDate строка даты YYYY-MM-DD в time или пусто если ввода не было.
func ParseHiredDate(s *string) (*time.Time, error) {
	if s == nil {
		return nil, nil
	}
	v := *s
	if v == "" {
		return nil, nil
	}
	t, err := time.ParseInLocation(time.DateOnly, v, time.UTC)
	if err != nil {
		return nil, fmt.Errorf("%w: hired_at должен быть датой YYYY-MM-DD", domain.ErrValidation)
	}
	return &t, nil
}
