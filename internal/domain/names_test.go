package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/eferro/uncertain-bc/internal/domain"
)

func TestNames_ListsTheNamesAProgramUses_InOrder(t *testing.T) {
	names, err := domain.Names("cost = loaded_cost(rate, 1.3) * 3k to 5k   # salary, overhead\nP(cost > budget)")

	require.NoError(t, err)
	assert.Equal(t, []string{"cost", "loaded_cost", "rate", "P", "cost", "budget"}, names)
}

func TestNames_Fails_WhenTheProgramCannotBeRead(t *testing.T) {
	_, err := domain.Names("x = 3 $ 4")

	assert.Error(t, err)
}
