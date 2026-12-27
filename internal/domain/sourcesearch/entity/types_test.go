package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchStatusPredicates(t *testing.T) {
	assert.True(t, SearchStatusInited.IsInited())
	assert.False(t, SearchStatusInited.IsSuccess())
	assert.False(t, SearchStatusInited.IsFailure())

	assert.True(t, SearchStatusSuccess.IsSuccess())
	assert.False(t, SearchStatusSuccess.IsInited())
	assert.False(t, SearchStatusSuccess.IsFailure())

	assert.True(t, SearchStatusFailure.IsFailure())
	assert.False(t, SearchStatusFailure.IsInited())
	assert.False(t, SearchStatusFailure.IsSuccess())
}

func TestSearchAcceptable(t *testing.T) {
	success := &Search{
		Status: SearchStatusSuccess,
		Result: &SearchResult{
			Items: []*SearchItem{{Url: "https://example.com", Title: "Example"}},
		},
	}
	require.NoError(t, success.Acceptable())

	inited := &Search{Status: SearchStatusInited}
	require.Error(t, inited.Acceptable())

	empty := &Search{Status: SearchStatusSuccess, Result: &SearchResult{}}
	require.Error(t, empty.Acceptable())
}
