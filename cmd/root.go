package cmd

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/spf13/cobra"
)

var VERSION = "???" // set externally by "go build"

type config struct {
	filenames   []string
	port        int32
	assetsDir   string
	styles      []string
	staticFiles fs.FS
	logAll      bool
}

func Execute(staticFiles fs.FS) {
	config := config{
		staticFiles: staticFiles,
	}
	rootCmd := &cobra.Command{
		Use:   "memora [filenames]",
		Short: "memora is spaced repetition flashcard app",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			config.filenames = args
			if err := run(config); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		},
	}
	rootCmd.PersistentFlags().BoolVarP(&config.logAll, "log-all", "", false, "log all requests (including assets)")
	rootCmd.PersistentFlags().Int32VarP(&config.port, "port", "p", 4567, "port to serve from")
	rootCmd.PersistentFlags().StringVar(&config.assetsDir, "assets", "", "override dir for static assets (HTML, CSS, JS...)")
	rootCmd.PersistentFlags().StringSliceVar(&config.styles, "style", make([]string, 0), "custom css filename")
	rootCmd.Version = VERSION

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
