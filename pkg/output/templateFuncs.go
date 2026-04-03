package output

import (
	"strings"

	"github.com/spf13/pflag"
	"golang.org/x/term"
)

func WrappedFlagUsages(flags *pflag.FlagSet) string {
	w, _, err := term.GetSize(0)
	if err != nil {
		w = 80
	}

	return flags.FlagUsagesWrapped(w)
}

func Indent(p int, s string) string {
	padding := strings.Repeat(" ", p)
	return padding + strings.ReplaceAll(s, "\n", "\n"+padding)
}
