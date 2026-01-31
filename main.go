package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getInput(prompt string, r *bufio.Reader) (string, error) {
	fmt.Print(prompt)
	input, err := r.ReadString('\n')

	return strings.TrimSpace(input), err
}

func createBill() Bill{
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Welcome to the Bill Management System")
	billName, _ := getInput("Enter the name for the bill: ", reader)

	bill := NewBill(billName)
	fmt.Println("Created the bill -", bill.name)
	return bill
}

func promptOptions(b Bill) {
	reader := bufio.NewReader(os.Stdin)
	options, _ := getInput("Chose a options: add item - a, update tip - t, save bll - s \n", reader)

	switch options {
		case "a":
			itemName, _ := getInput("Enter item name: ", reader)
			itemPriceStr, _ := getInput("Enter item price: ", reader)
			p, err := strconv.ParseFloat(itemPriceStr, 64)
			if err != nil {
				fmt.Println("Invalid price. Please try again.")
				promptOptions(b)
			}
			b.addItem(itemName, p)
			fmt.Println("Item added successfully.")
			promptOptions(b)
		case "t":
			tipStr, _ := getInput("Enter tip amount: ", reader)
			tip, err := strconv.ParseFloat(tipStr, 64)
			if err != nil {
				fmt.Println("Invalid tip amount. Please try again.")
				promptOptions(b)
			}
			b.updateTip(tip)
			fmt.Println("Tip updated successfully.")
			promptOptions(b)
		case "s":
			b.save()
			fmt.Println("Bill saved successfully.")
		default:
			fmt.Println("Invalid option. Please try again.")
			promptOptions(b)
	}
}
func main() {
	bill:=createBill()
	promptOptions(bill)
}