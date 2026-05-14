package httpserver

import (
	"testing"

	"github.com/stretchr/testify/require"

	"org-structure-api/internal/domain"
)

func TestDecodePatchDepartment_parentNullAndNameTogether(t *testing.T) {
	raw := []byte(`{"name":" X ","parent_id":null}`)
	got, err := decodePatchDepartment(raw)
	require.NoError(t, err)
	require.True(t, got.NameSet)
	require.NotNil(t, got.Name)
	require.Equal(t, " X ", *got.Name)
	require.True(t, got.ParentIDSet)
	require.Nil(t, got.ParentID)
}

func TestDecodePatchDepartment_parentNumber(t *testing.T) {
	raw := []byte(`{"parent_id":10}`)
	got, err := decodePatchDepartment(raw)
	require.NoError(t, err)
	require.False(t, got.NameSet)
	require.True(t, got.ParentIDSet)
	require.NotNil(t, got.ParentID)
	require.EqualValues(t, 10, *got.ParentID)
}

func TestDecodePatchDepartment_parentIdZero(t *testing.T) {
	_, err := decodePatchDepartment([]byte(`{"parent_id":0}`))
	require.Error(t, err)
	require.ErrorIs(t, err, domain.ErrBadRequest)
}

func TestDecodePatchDepartment_emptyObject(t *testing.T) {
	_, err := decodePatchDepartment([]byte(`{}`))
	require.Error(t, err)
	require.ErrorIs(t, err, domain.ErrBadRequest)
}

func TestDecodePatchDepartment_whitespaceOnly(t *testing.T) {
	_, err := decodePatchDepartment([]byte("  \t  "))
	require.Error(t, err)
	require.ErrorIs(t, err, domain.ErrBadRequest)
}

func TestDecodePatchDepartment_parentNullOnly(t *testing.T) {
	got, err := decodePatchDepartment([]byte(`{"parent_id":null}`))
	require.NoError(t, err)
	require.True(t, got.ParentIDSet)
	require.Nil(t, got.ParentID)
}

func TestDecodePatchDepartment_invalidJSON(t *testing.T) {
	_, err := decodePatchDepartment([]byte(`{`))
	require.Error(t, err)
	require.ErrorIs(t, err, domain.ErrBadRequest)
}

func TestParseDepth_defaultAndBounds(t *testing.T) {
	d, err := parseDepth("")
	require.NoError(t, err)
	require.Equal(t, 1, d)

	d, err = parseDepth("5")
	require.NoError(t, err)
	require.Equal(t, 5, d)

	d, err = parseDepth("1")
	require.NoError(t, err)
	require.Equal(t, 1, d)

	_, err = parseDepth("6")
	require.Error(t, err)

	_, err = parseDepth("10")
	require.Error(t, err)

	_, err = parseDepth("0")
	require.Error(t, err)

	_, err = parseDepth("-1")
	require.Error(t, err)
}

func TestParseBoolDefault(t *testing.T) {
	v, err := parseBoolDefault("", true)
	require.NoError(t, err)
	require.True(t, v)

	v, err = parseBoolDefault("false", true)
	require.NoError(t, err)
	require.False(t, v)

	_, err = parseBoolDefault("maybe", true)
	require.Error(t, err)
}
