package main

import (
	"fmt"
	"math"
	"os"
)

func show() {
	fmt.Println("Cinema:")
	fmt.Print(" ")
	for i := 0; i < seats; i++ {
		fmt.Printf(" %d", i+1)
	}
	fmt.Println()
	for i := 0; i < rows; i++ {
		fmt.Print(i + 1)
		for j := 0; j < seats; j++ {
			fmt.Printf(" %s", cinema[i][j])
		}
		fmt.Println()
	}
}

func buy() {
	var row int
	var seat int
	for {
		fmt.Println("Enter a row number:")
		fmt.Scan(&row)
		fmt.Println("Enter a seat number in that row:")
		fmt.Scan(&seat)

		if row-1 >= rows || seat-1 >= seats {
			fmt.Println("Wrong input!")
		} else if cinema[row-1][seat-1] == "B" {
			fmt.Println("That ticket has already been purchased!")
		} else {
			break
		}
	}

	fmt.Print("Ticket price: $")
	if rows*seats <= 60 || float64(row) <= math.Floor(float64(rows/2)) {
		fmt.Println("10")
		income += 10
	} else {
		fmt.Println("8")
		income += 8
	}

	cinema[row-1][seat-1] = "B"

	bought++
}

func stat() {
	fmt.Printf("Number of purchased tickets: %d\n", bought)
	fmt.Printf("Percentage: %.2f%%\n", float64(bought)/float64(rows*seats)*100)
	fmt.Printf("Current income: $%d\n", income)
	fmt.Printf("Total income: $%d\n", total)
}

var rows, seats, income, bought, total int
var cinema [][]string

func main() {
	fmt.Println("Enter the number of rows:")
	fmt.Scan(&rows)
	fmt.Println("Enter the number of seats in each row:")
	fmt.Scan(&seats)
	cinema = make([][]string, rows)
	for i := 0; i < rows; i++ {
		cinema[i] = make([]string, seats)
		for j := 0; j < seats; j++ {
			cinema[i][j] = "S"
		}
	}
	if rows*seats <= 60 {
		total = rows * seats * 10
	} else {
		frontRows := rows / 2
		backRows := rows - frontRows
		total = (frontRows * seats * 10) + (backRows * seats * 8)
	}

	for {
		fmt.Println("1. Show the seats\n2. Buy a ticket\n3. Statistics\n0. Exit")
		var option int
		fmt.Scan(&option)
		switch option {
		case 0:
			os.Exit(1)
		case 1:
			show()
		case 2:
			buy()
		case 3:
			stat()
		}
	}
}
