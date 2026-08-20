/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"
	"alpha/expense"
	"github.com/spf13/cobra"
)




// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new expense",

	Run: func(cmd *cobra.Command, args []string) {
		if amount<0{
			fmt.Println("amount must be greater then 0")
			return
		}
		newExpense:=expense.Expense{
			Category: category,
			Amount: amount,
			Description: description,
		}
		expense.AddExpense(newExpense)
		fmt.Println("expense is added")
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().Float64Var(&amount,"amount",0,"Expense amount")
	addCmd.Flags().StringVar(&category,"category","","Expense category")
	addCmd.Flags().StringVar(&description,"description","","Expense description")
	addCmd.MarkFlagRequired("amount")


	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// addCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// addCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
