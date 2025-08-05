package main

import (
	"log"

	"github.com/christopherganda/go-database-generator/command"
	"github.com/spf13/cobra"
)

var (
	rootCmd = &cobra.Command{
		Use:   "dbgen",
		Short: "Go Database Code Generator",
	}
)

func init() {
	rootCmd.AddCommand(command.GenQueries)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
