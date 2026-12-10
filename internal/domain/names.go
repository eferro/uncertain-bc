package domain

// Names lists the identifiers a program uses, in order and with repeats:
// variables, functions and parameters alike, but not the keyword `to`. It
// only reads the tokens, so it works on a program that would not evaluate.
func Names(program string) ([]string, error) {
	tokens, err := lex(program)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, tok := range tokens {
		if tok.kind == tokenIdent {
			names = append(names, tok.text)
		}
	}
	return names, nil
}
