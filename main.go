/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package main

import (
	"fmt"
	// "alpha/expense"
	"alpha/cmd"
)

func main() {
	fmt.Println("Expense Tracker")
	
	cmd.Execute()

	// addCmd:=flag.NewFlagSet("add",flag.ExitOnError)
	// listCmd:=flag.NewFlagSet("list",flag.ExitOnError)
	// totalCmd:=flag.NewFlagSet("total",flag.ExitOnError)
	// updateCmd:=flag.NewFlagSet("update",flag.ExitOnError)
	// deleteCmd:=flag.NewFlagSet("delete",flag.ExitOnError)

	// // Add command flags
	// amount:=addCmd.Float64("amount",0,"Expense amount")
	// category:=addCmd.String("category","","Expense category")
	// description:=addCmd.String("description","","Expense description")

	// // Update command flags
	// updateID:=updateCmd.Int("id", 0, "Expense ID")
	// updateAmount:=updateCmd.Float64("amount", 0,"Expense amount")
	// updateCategory:=updateCmd.String("category","","Expense category")
	// updateDescription:=updateCmd.String("description","","Expense description")

	// // Delete command flags
	// deleteID:=deleteCmd.Int("id",0,"Expense ID")

	// if len(os.Args)<2{
	// 	fmt.Println("Expected a command")
	// 	fmt.Println("Available commands: add, list, total, update, delete")
	// 	return
	// }

	// switch os.Args[1]{

	// case "add":
	// 	addCmd.Parse(os.Args[2:])

	// 	newExpense:=expense.Expense{
	// 		Amount:      *amount,
	// 		Category:    *category,
	// 		Description: *description,
	// 	}

	// 	expense.AddExpense(newExpense)

	// case "list":
	// 	listCmd.Parse(os.Args[2:])

	// 	expense.ListExpenses()

	// case "total":
	// 	totalCmd.Parse(os.Args[2:])

	// 	expense.ShowTotal()

	// case "update":
	// 	updateCmd.Parse(os.Args[2:])

	// 	updatedExpense:=expense.Expense{
	// 		ID:          *updateID,
	// 		Amount:      *updateAmount,
	// 		Category:    *updateCategory,
	// 		Description: *updateDescription,
	// 	}

	// 	expense.Update(updatedExpense)

	// case "delete":
	// 	deleteCmd.Parse(os.Args[2:])

	// 	fmt.Println(expense.DeleteExpense(*deleteID))

	// default:
	// 	fmt.Println("Unknown command:", os.Args[1])
	// }
}