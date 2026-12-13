package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/eferro/uncertain-bc/internal/domain"
)

func inputsOf(t *testing.T, env domain.Env, program, expr string) domain.Inputs {
	t.Helper()
	_, err := domain.Evaluate(program, env)
	require.NoError(t, err)
	_, inputs, err := domain.Inspect(expr, env)
	require.NoError(t, err)
	return inputs
}

func TestInspect_ListsTheUncertainVariablesTheExpressionReads(t *testing.T) {
	inputs := inputsOf(t, domain.NewEnv(1, samples), "a = 1 to 2\nb = 3 to 4\nc = 5 to 6", "a + b")

	assert.Equal(t, domain.Inputs{"a": true, "b": true}, inputs)
}

func TestInspect_FollowsDerivedVariablesToTheirInputs(t *testing.T) {
	inputs := inputsOf(t, domain.NewEnv(1, samples), "a = 1 to 2\nmid = a * 2\ntop = mid + 1", "top")

	assert.Equal(t, domain.Inputs{"a": true}, inputs)
}

func TestInspect_CountsAVariableThatAddsItsOwnSamples(t *testing.T) {
	inputs := inputsOf(t, domain.NewEnv(1, samples), "users = 100 to 1000\nrequests = users * (50 to 200)", "requests")

	assert.Equal(t, domain.Inputs{"users": true, "requests": true}, inputs)
}

func TestInspect_CountsListsAndDistributionsAsInputs(t *testing.T) {
	inputs := inputsOf(t, domain.NewEnv(1, samples), "a = [1, 2, 3]\nb = poisson(4)", "a + b")

	assert.Equal(t, domain.Inputs{"a": true, "b": true}, inputs)
}

func TestInspect_LeavesOutPlainNumbers(t *testing.T) {
	inputs := inputsOf(t, domain.NewEnv(1, samples), "k = 5\na = 1 to 2\nm = a * k", "m")

	assert.Equal(t, domain.Inputs{"a": true}, inputs)
}

func TestInspect_FollowsTheGlobalsAFunctionReads_ButNotItsParameters(t *testing.T) {
	program := "units = 10 to 20\nprice = 1 to 2\nrevenue(units) = units * price\nr = revenue(5)"

	inputs := inputsOf(t, domain.NewEnv(1, samples), program, "r")

	assert.Equal(t, domain.Inputs{"price": true}, inputs)
}

func TestInspect_IgnoresAnOuterParameterThatAnInnerFunctionSees(t *testing.T) {
	program := "x = 1 to 2\ninner(y) = y + x\nouter(x) = inner(1)"

	inputs := inputsOf(t, domain.NewEnv(1, samples), program, "outer(5)")

	assert.Equal(t, domain.Inputs{}, inputs)
}

func TestInspect_FollowsTheArgumentsOfAFunctionCall(t *testing.T) {
	inputs := inputsOf(t, domain.NewEnv(1, samples), "double(x) = x * 2\na = 1 to 2", "double(a)")

	assert.Equal(t, domain.Inputs{"a": true}, inputs)
}

func TestInspect_CountsAnOverrideWithARangeAsAnInput(t *testing.T) {
	env := domain.NewEnv(1, samples)
	override(t, env, "cost", "1 to 2")

	inputs := inputsOf(t, env, "cost = 7\ntotal = cost * 3", "total")

	assert.Equal(t, domain.Inputs{"cost": true}, inputs)
}

func TestInspect_FollowsAnOverrideComputedFromOtherVariables(t *testing.T) {
	env := domain.NewEnv(1, samples)
	_, err := domain.Evaluate("price = 1 to 2", env)
	require.NoError(t, err)
	override(t, env, "units", "price * 10")

	inputs := inputsOf(t, env, "units = 5 to 6", "units")

	assert.Equal(t, domain.Inputs{"price": true}, inputs)
}

func TestInspect_CountsObservedDataAsAnInput(t *testing.T) {
	env := domain.NewEnv(1, samples)
	require.NoError(t, domain.OverrideData("lead", []float64{3, 5, 8}, env))

	inputs := inputsOf(t, env, "", "lead * 2")

	assert.Equal(t, domain.Inputs{"lead": true}, inputs)
}

func TestInspect_StopsAtAVariableThatReadsItself(t *testing.T) {
	inputs := inputsOf(t, domain.NewEnv(1, samples), "x = 1 to 2\nx = x * 2", "x")

	assert.Equal(t, domain.Inputs{}, inputs)
}

func TestInspect_KeepsTheLatestAssignmentOfAName(t *testing.T) {
	inputs := inputsOf(t, domain.NewEnv(1, samples), "a = 1 to 2\nx = 3 to 4\nx = a * 2", "x")

	assert.Equal(t, domain.Inputs{"a": true}, inputs)
}

func TestInspect_ReportsAnUnknownVariable(t *testing.T) {
	_, _, err := domain.Inspect("nobody", domain.NewEnv(1, samples))

	assert.ErrorContains(t, err, "unknown variable 'nobody'")
}

func TestInspect_EvaluatesAnExpression_WithoutBindingLast(t *testing.T) {
	env := domain.NewEnv(1, samples)
	_, err := domain.Evaluate("x = 2", env)
	require.NoError(t, err)

	got, _, err := domain.Inspect("x * 3", env)

	require.NoError(t, err)
	assert.Equal(t, domain.Scalar(6), got)
	_, bound := env.Variable("last")
	assert.False(t, bound)
}

func TestInspect_RejectsMoreThanOneExpression(t *testing.T) {
	_, _, err := domain.Inspect("1; 2", domain.NewEnv(1, samples))

	assert.Error(t, err)
}
