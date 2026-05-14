package validate

import (
	"testing"

	"github.com/stretchr/testify/require"

	"org-structure-api/internal/domain"
)

func TestValidateNonEmptyLimitedString_trimAndLength(t *testing.T) {
	got, err := ValidateNonEmptyLimitedString("full_name", "  Ivan  ", true)
	require.NoError(t, err)
	require.Equal(t, "Ivan", got)

	_, err = ValidateNonEmptyLimitedString("full_name", "   ", true)
	require.Error(t, err)
	require.ErrorIs(t, err, domain.ErrValidation)
}
