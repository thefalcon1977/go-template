package app

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRun_RequiresContextAndConfig(t *testing.T) {
	require.Error(t, Run(nil, nil))
	require.Error(t, Run(context.Background(), nil))
}
