package main

import (
	"os"

	"filebrowser-practice/cmd"
	"filebrowser-practice/errors"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(errors.GetExitCode(err))
	}
}
