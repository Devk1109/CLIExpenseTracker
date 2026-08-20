package expense
import (
	"encoding/json"
	"fmt"
	"os"
)

const fileName="expenses.json"

func SaveExpense(expenses []Expense){
	data,err:=json.Marshal(expenses)
	if err!=nil{
		fmt.Println("error converting expenses to JSON:",err)
		return 
	}
	err=os.WriteFile(fileName,data,0644)
	if err!=nil{
		fmt.Println("error while saving expenese:",err)
		return
	}
	fmt.Println("Expenses saved successfully.")
}

func LoadExpenses() []Expense{
	data,err:=os.ReadFile(fileName)
	if err!=nil{
		fmt.Println("Error reading file:", err)
		return []Expense{}
	}
	var expenses []Expense
	err=json.Unmarshal(data,&expenses)
	if err!=nil{
		fmt.Println("error loading expenese:",err)
		return []Expense{}

	}
	return expenses
}