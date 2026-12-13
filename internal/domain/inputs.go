package domain

// Inputs is the set of variables an expression's uncertainty comes from:
// those it reads, directly or through other variables, whose value drew
// samples of its own (ADR 0074).
type Inputs map[string]bool

// origin is how a variable got its value: whether evaluating it drew random
// samples, and which variables it read.
type origin struct {
	drew  bool
	reads []string
}

// trace collects, while an expression evaluates, the variables it reads and
// whether it draws samples. Function parameters are locals, not reads.
type trace struct {
	reads map[string]bool
	drew  bool
}

func (t *trace) origin() origin {
	reads := make([]string, 0, len(t.reads))
	for name := range t.reads {
		reads = append(reads, name)
	}
	return origin{drew: t.drew, reads: reads}
}

func (e Env) read(name string) {
	if e.trace != nil && !e.locals[name] {
		e.trace.reads[name] = true
	}
}

func (e Env) traced(expr node) (Value, origin, error) {
	e.trace = &trace{reads: map[string]bool{}}
	value, err := expr.evaluate(e)
	return value, e.trace.origin(), err
}

// Inspect evaluates one expression without binding anything, not even
// last, so a question about the session leaves it as it was. It also gives
// the inputs the expression depends on.
func Inspect(source string, env Env) (Value, Inputs, error) {
	expr, err := parseExpression(source)
	if err != nil {
		return nil, nil, err
	}
	value, o, err := env.traced(expr)
	if err != nil {
		return nil, nil, err
	}
	return value, env.inputsOf(o.reads), nil
}

func (e Env) inputsOf(reads []string) Inputs {
	inputs := Inputs{}
	seen := map[string]bool{}
	pending := reads
	for len(pending) > 0 {
		name := pending[0]
		pending = pending[1:]
		if seen[name] {
			continue
		}
		seen[name] = true
		o := e.origins[name]
		if o.drew {
			inputs[name] = true
		}
		pending = append(pending, o.reads...)
	}
	return inputs
}
