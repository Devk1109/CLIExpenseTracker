/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"alpha/expense"
	"fmt"

	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "liat all the entries",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("list:")
		expense.ListExpenses()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
