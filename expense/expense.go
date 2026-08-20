package expense

import (
	"fmt"
)

type Expense struct {
	ID			int		`json:"id"`
	Amount		float64	`json:"amount"`
	Category	string	`json:"category"`
	Description string	`json:"description"`
}

func (e Expense)list(){
	fmt.Println("ID:",e.ID)
	fmt.Println("Amount:",e.Amount)
	fmt.Println("Category:",e.Category)
	fmt.Println("Description:",e.Description)
}

func ListExpenses(){
	expenses:=LoadExpenses()
	for i,expenese:=range expenses{
		fmt.Println("expense no.:",i)
		expenese.list()
	}
}
func AddExpense(newExpense Expense){
	expenses:=LoadExpenses()
	newExpense.ID=len(expenses)+1
	expenses=append(expenses, newExpense)
	SaveExpense(expenses)
}

func ShowTotal(){
	expenses:=LoadExpenses()
	var total float64
	for _,expense:=range expenses{
		total+=expense.Amount
	}

	fmt.Println("Total:",total)
}

func  DeleteExpense(id int)string {
	expenses:=LoadExpenses()
	for i,expense:=range expenses{
		if expense.ID==id{
			expenses=append(expenses[:i],expenses[i+1:]...)
			SaveExpense(expenses)
			return ("entry have been deleted")
		}
	}
	
	return ("entry is not found")
}

func Update(updatedExpense Expense){
	expenses:=LoadExpenses()
	for i:=range expenses{
		if(expenses[i].ID==updatedExpense.ID){
			expenses[i]=updatedExpense
			SaveExpense(expenses)
			fmt.Println("Expense updated")
			return
		}
	}
	fmt.Println("Expense not found")
	
}