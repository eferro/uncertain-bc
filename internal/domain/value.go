package domain

import (
	"math"
	"math/rand/v2"
	"slices"
)

type Value interface {
	isValue()
}

type Scalar float64

func (Scalar) isValue() {}

type SampleSet []float64

func (SampleSet) isValue() {}

// An Estimate is a plain number read from samples (a mean, a quantile): it
// computes like a Scalar, and arithmetic on it stays an Estimate, but it
// carries Monte Carlo noise, so it is printed rounded (ADR 0070).
type Estimate float64

func (Estimate) isValue() {}

type Probability float64

func (Probability) isValue() {}

// An Event is a comparison of uncertain values, sample by sample: 1 where it
// holds and 0 where it does not. It keeps its samples, so it computes like a
// SampleSet, and it is shown as the probability that it happens (ADR 0066).
type Event []float64

func (Event) isValue() {}

func (e Event) Probability() float64 { return mean(e) }

// Shown is a value as it is printed and checked: an Event becomes the
// probability that it happens; anything else stays as it is (ADR 0066).
func Shown(v Value) Value {
	if event, ok := v.(Event); ok {
		return Probability(event.Probability())
	}
	return v
}

// Samples returns the samples of an uncertain value, SampleSet or Event.
func Samples(v Value) (SampleSet, bool) {
	switch v := v.(type) {
	case SampleSet:
		return v, true
	case Event:
		return SampleSet(v), true
	}
	return nil, false
}

// Quantile interpolates linearly between the two nearest sorted finite
// samples (Hyndman & Fan type 7, the default in R and NumPy). Non-finite
// samples are ignored (SPEC §4 rule 6).
func (s SampleSet) Quantile(q float64) float64 {
	sorted := slices.Sorted(slices.Values(s.finite()))
	if len(sorted) == 0 {
		return math.NaN()
	}
	h := q * float64(len(sorted)-1)
	lower := int(h)
	if lower == len(sorted)-1 {
		return sorted[lower]
	}
	return sorted[lower] + (h-float64(lower))*(sorted[lower+1]-sorted[lower])
}

func (s SampleSet) Mean() float64 { return mean(s) }

func (s SampleSet) Stdev() float64 { return stdev(s) }

func (s SampleSet) Dropped() int {
	return len(s) - len(s.finite())
}

func (s SampleSet) finite() []float64 {
	finite := make([]float64, 0, len(s))
	for _, x := range s {
		if IsFinite(x) {
			finite = append(finite, x)
		}
	}
	return finite
}

// IsFinite tells the samples that summaries and correlations count from the
// NaN and infinities that division by zero leaves (SPEC §4 rule 6).
func IsFinite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}

func finiteValues(v Value) []float64 {
	if s, ok := Samples(v); ok {
		return s.finite()
	}
	x, _ := scalarOf(v)
	return []float64{x}
}

type Env struct {
	source     *rand.PCG
	rng        *rand.Rand
	samples    int
	variables  map[string]Value
	functions  map[string]definition
	overridden map[string]bool
	origins    map[string]origin
	locals     map[string]bool
	trace      *trace
	depth      int
}

func NewEnv(seed uint64, samples int) Env {
	source := rand.NewPCG(seed, seed)
	return Env{
		source: source, rng: rand.New(source), samples: samples,
		variables: predefined(), functions: map[string]definition{}, overridden: map[string]bool{},
		origins: map[string]origin{},
	}
}

func predefined() map[string]Value {
	return map[string]Value{"pi": Scalar(math.Pi), "e": Scalar(math.E)}
}

func (e Env) Variable(name string) (Value, bool) {
	value, ok := e.variables[name]
	return value, ok
}

func (e Env) Reseed(seed uint64) {
	e.source.Seed(seed, seed)
}

// WithSamples keeps the random stream but forgets variables, whose sample
// sets would no longer match the new count, and their overrides with them.
func (e Env) WithSamples(samples int) Env {
	return Env{
		source: e.source, rng: e.rng, samples: samples,
		variables: predefined(), functions: e.functions, overridden: map[string]bool{},
		origins: map[string]origin{},
	}
}

func (e Env) draw(sample func(*rand.Rand) float64) SampleSet {
	if e.trace != nil {
		e.trace.drew = true
	}
	set := make(SampleSet, e.samples)
	for i := range set {
		set[i] = sample(e.rng)
	}
	return set
}

// combine applies op pairwise (SPEC §4 rule 1): sample i with sample i,
// with a scalar standing for the same value in every sample.
func combine(op func(a, b float64) float64, left, right Value) Value {
	l, leftIsScalar := scalarOf(left)
	r, rightIsScalar := scalarOf(right)
	if leftIsScalar && rightIsScalar {
		return plainNumber(op(l, r), left, right)
	}
	out := make(SampleSet, max(size(left), size(right)))
	for i := range out {
		out[i] = op(at(left, i), at(right, i))
	}
	return out
}

// plainNumber keeps a result read from samples an Estimate (ADR 0070).
func plainNumber(x float64, operands ...Value) Value {
	for _, operand := range operands {
		if _, estimated := operand.(Estimate); estimated {
			return Estimate(x)
		}
	}
	return Scalar(x)
}

// AsSamples gives v as n samples, a plain number standing for the same value
// in every sample, as in arithmetic (SPEC §4 rule 1).
func AsSamples(v Value, n int) SampleSet {
	samples := make(SampleSet, n)
	for i := range samples {
		samples[i] = at(v, i)
	}
	return samples
}

func size(v Value) int {
	if s, ok := Samples(v); ok {
		return len(s)
	}
	return 1
}

func at(v Value, i int) float64 {
	if s, ok := Samples(v); ok {
		return s[i]
	}
	x, _ := scalarOf(v)
	return x
}

func scalarOf(v Value) (float64, bool) {
	switch v := v.(type) {
	case Scalar:
		return float64(v), true
	case Probability:
		return float64(v), true
	case Estimate:
		return float64(v), true
	}
	return 0, false
}

func mean(v Value) float64 {
	values := finiteValues(v)
	total := 0.0
	for _, x := range values {
		total += x
	}
	return total / float64(len(values))
}
