package cli

import "github.com/spf13/cobra"

// Runnable is a cobra-compatible command handler that returns an [error].
type Runnable func(cmd *cobra.Command, args []string) error
