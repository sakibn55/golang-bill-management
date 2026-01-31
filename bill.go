package main

import (
	"fmt"
	"os"
)

type Bill struct {
	name  string
	items map[string]float64
	tip   float64
}

func NewBill(name string) Bill {
	b := Bill{
		name:  name,
		items: map[string]float64{},
		tip:   0,
	}
	return b
}

func (b *Bill) addItem(name string, price float64) {
	b.items[name] = price
}

func (b *Bill) updateTip(tip float64) {
	b.tip = tip
}

func (b *Bill) format() string {
	formattedBill := "Bill Breakdown:\n"
	var total float64 = 0
	for k, v := range b.items {
		formattedBill += k + ": $" + fmt.Sprintf("%.2f", v) + "\n"
		total += v
	}
	formattedBill += "Tip: $" + fmt.Sprintf("%.2f", b.tip) + "\n"
	total += b.tip
	formattedBill += "Total: $" + fmt.Sprintf("%.2f", total) + "\n"
	return formattedBill
}

func (b *Bill) save() {
	data := []byte(b.format())
	error := os.WriteFile(b.name+".txt", data, 0644)
	if error != nil {
		fmt.Println("Error saving the bill:", error)
	}
	fmt.Println("File save successfully")
}