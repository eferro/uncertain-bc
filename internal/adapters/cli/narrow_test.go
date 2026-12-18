package cli_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNarrow_LeavesOutTheTailIntervalAndTheSparkline(t *testing.T) {
	got := run(t, "", "--narrow", "-e", "1 to 10")

	assert.Equal(t, outcome{code: 0, stdout: "≈ 3.17   90% [0.999 … 9.71]\n"}, got)
}

func TestNarrow_KeepsTheQuantilesAndLeavesOutTheSparkline(t *testing.T) {
	got := run(t, "", "--narrow", "--quantiles", "10,90", "-e", "1 to 10")

	assert.Equal(t, outcome{code: 0, stdout: "≈ 3.17   p10 1.28   p90 7.58\n"}, got)
}

func TestNarrow_AppliesToTheVariablesListedInTheRepl(t *testing.T) {
	got := interactive(t, "x = 1 to 10\n:vars\n", "--narrow")

	assert.Equal(t, "x = ≈ 3.17   90% [0.999 … 9.71]\nx = ≈ 3.17   90% [0.999 … 9.71]\n\n", withoutPrompts(got.stdout))
}

func TestNarrow_DrawsHistogramBarsHalfAsLong(t *testing.T) {
	got := interactive(t, ":hist 1 to 10\n", "--narrow")

	assert.Contains(t, got.stdout, "┤"+strings.Repeat("█", 25)+"\n")
	assert.NotContains(t, got.stdout, strings.Repeat("█", 26))
}

func TestNarrow_IsAUsageError_WithAMachineOutput(t *testing.T) {
	want := outcome{code: 2, stderr: "ubc: --narrow cannot be combined with --json or --plain\n"}

	assert.Equal(t, want, run(t, "", "--narrow", "--json", "-e", "1"))
	assert.Equal(t, want, run(t, "", "--narrow", "--plain", "-e", "1"))
}
