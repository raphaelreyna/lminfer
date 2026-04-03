package output

import (
	"fmt"

	"github.com/spf13/cobra"
)

type UsageError struct {
	Err error
}

func UsageErrorF(format string, args ...interface{}) error {
	return UsageError{Err: fmt.Errorf(format, args...)}
}

func (n UsageError) Error() string {
	return n.Err.Error()
}

func HandleUsageErrors(outputUsage func(), next func(cmd *cobra.Command, args []string) error) func(cmd *cobra.Command, args []string) error {
	return func(cmd *cobra.Command, args []string) error {
		err := next(cmd, args)
		if _, ok := err.(UsageError); ok {
			outputUsage()
		}
		return err
	}
}
