package main

import (
	"github.com/bindrcli/bindr/cmd"
	"github.com/bindrcli/bindr/internal/logging"
)

func main() {
	defer logging.RecoverPanic("main", func() {
		logging.ErrorPersist("Application terminated due to unhandled panic")
	})

	cmd.Execute()
}
