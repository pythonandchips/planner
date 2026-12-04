package plan

// NextLetters returns the letters after s in the sequence a ... z, aa, ab ..., as Ruby's String#succ does
// for lowercase letters.
func NextLetters(s string) string {
	b := []byte(s)
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] != 'z' {
			b[i]++
			return string(b)
		}
		b[i] = 'a'
	}
	return "a" + string(b)
}

// FreeName returns base when it is not taken, or else the first of base-a, base-b ... base-z, base-aa ...
// that is not taken.
func FreeName(base string, taken func(string) bool) string {
	name := base
	letters := "a"
	for taken(name) {
		name = base + "-" + letters
		letters = NextLetters(letters)
	}
	return name
}
