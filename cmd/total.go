/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"alpha/expense"
	"fmt"
	"github.com/spf13/cobra"
)

// totalCmd represents the total command
var totalCmd = &cobra.Command{
	Use:   "total",
	Short: "sum of all expenses",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("total called")
		expense.ShowTotal()
	},
}

func init() {
	rootCmd.AddCommand(totalCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// totalCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// totalCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
