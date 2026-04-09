package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func numSlice() {
	// make a slice 
	tempSlice := make([]int, 3)

	// implement count to track how many numbers we've added
	count := 0
	
	for {
		var input string
		fmt.Print("Enter an integer (or 'X' to quit): ")
		fmt.Scan(&input)
		
		// check for the exit condition
		if strings.ToUpper(input) == "X" {
			break
		}
		// Convert input string to integer
        num, err := strconv.Atoi(input)
		if err != nil{
			fmt.Println("Invalid input. Please enter an integer")
			continue
		}
		// fill the initial 3 slots
		if count < 3 {
			tempSlice[count] = num
		} else {
			tempSlice = append(tempSlice, num)
		}
		count++
		// SORT slice
		permSlice := tempSlice[:count]
	    sort.Ints(permSlice)
	    fmt.Println(permSlice)
	}
	
}	


func main () {
	numSlice()
}
