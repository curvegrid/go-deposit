package main

import (
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExtractVCSInfo(t *testing.T) {
	t.Parallel()

	// Empty settings
	revision, modified := extractVCSInfo([]debug.BuildSetting{})
	require.Empty(t, revision)
	require.False(t, modified)

	// Revision and modified flag present
	revision, modified = extractVCSInfo([]debug.BuildSetting{
		{Key: "vcs.revision", Value: "abc123"},
		{Key: "vcs.modified", Value: "true"},
	})
	require.Equal(t, "abc123", revision)
	require.True(t, modified)
}
