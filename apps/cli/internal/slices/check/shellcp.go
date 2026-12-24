package check

import (
	"path"
	"strings"
)

// cpWrites returns the paths one cp writes (issue #1514): its destination, and
// the name each source gets in it when the destination is a folder. cp only
// reads its sources. A form whose destination the guard cannot tell, or that
// links to the source, is judged on every operand, as mv is.
func cpWrites(args []string, st cdState) []writeWord {
	dest, sources, ok := cpOperands(args)
	if !ok {
		var out []writeWord
		for _, o := range operands(args, true) {
			out = append(out, st.word(o, true))
		}
		if dest != "" {
			out = append(out, st.word(dest, true))
		}
		return out
	}
	out := []writeWord{st.word(dest, true)}
	for _, s := range sources {
		switch base := path.Base(s); base {
		case ".", "..", "/":
			// The content of the folder goes into dest, which is judged above.
		default:
			out = append(out, st.word(strings.TrimSuffix(dest, "/")+"/"+base, true))
		}
	}
	return out
}

// cpOperands splits the operands of a cp into its destination and its sources.
// ok is false when the words do not tell them apart: no destination, a brace
// (it can expand into several operands), a redirection (its words stay among
// the arguments, see shellSegments), an option that takes the next word, or
// --parents. It is false too for a link (-l, -s), which gives a way to write
// the source later.
func cpOperands(args []string) (dest string, sources []string, ok bool) {
	ok = true
	var ops []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		next := func() string {
			if i+1 < len(args) {
				i++
				return args[i]
			}
			ok = false
			return ""
		}
		switch {
		case a == "--":
			ops = append(ops, args[i+1:]...)
			i = len(args)
		case a == "-" || !strings.HasPrefix(a, "-"):
			ops = append(ops, a)
		case strings.HasPrefix(a, "--"):
			// GNU cp takes any unique start of a long option.
			name, value, hasValue := strings.Cut(a, "=")
			starts := func(options ...string) bool {
				for _, o := range options {
					if strings.HasPrefix(o, name) {
						return true
					}
				}
				return false
			}
			switch {
			case starts("--target-directory"):
				if !hasValue {
					value = next()
				}
				dest = value
			case starts("--link", "--symbolic-link", "--parents"),
				!hasValue && starts("--suffix", "--sparse", "--no-preserve"):
				ok = false
			}
		default:
			for j := 1; j < len(a); j++ {
				if strings.IndexByte("Sls", a[j]) >= 0 {
					ok = false
					break
				}
				if a[j] == 't' {
					if dest = a[j+1:]; dest == "" {
						dest = next()
					}
					break
				}
			}
		}
	}
	for _, a := range args {
		if strings.ContainsAny(a, "{<>") {
			ok = false
		}
	}
	switch {
	case dest != "":
		return dest, ops, ok
	case len(ops) < 2:
		return "", ops, false
	}
	return ops[len(ops)-1], ops[:len(ops)-1], ok
}
