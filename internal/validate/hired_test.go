package validate

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"org-structure-api/internal/domain"
)

func TestParseHiredDate_valid(t *testing.T) {
	s := "2024-06-15"
	got, err := ParseHiredDate(&s)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, 2024, got.UTC().Year())
	require.Equal(t, time.June, got.UTC().Month())
	require.Equal(t, 15, got.UTC().Day())
}

func TestParseHiredDate_invalid(t *testing.T) {
	s := "not-a-date"
	_, err := ParseHiredDate(&s)
	require.Error(t, err)
	require.ErrorIs(t, err, domain.ErrValidation)
}

func TestParseHiredDate_nilAndEmpty(t *testing.T) {
	got, err := ParseHiredDate(nil)
	require.NoError(t, err)
	require.Nil(t, got)
	empty := ""
	got2, err := ParseHiredDate(&empty)
	require.NoError(t, err)
	require.Nil(t, got2)
}
