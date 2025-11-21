package main

import "fmt"

// FUNCTION FIZZBUZZ
func fizzBuzz(n int) []string {
	var result []string
	for i := 1; i <= n; i++ {
		if i%3 == 0 && i%5 == 0 {
			result = append(result, "FizzBuzz")
		} else if i%3 == 0 {
			result = append(result, "Fizz")
		} else if i%5 == 0 {
			result = append(result, "Buzz")
		} else {
			result = append(result, fmt.Sprintf("%d", i))
		}
	}
	return result
}

// MAIN FUNCTION
func main() {
	var input int
	fmt.Println("=====	Program FizzBuzz =====")
	fmt.Print("Masukkan angka: ")
	fmt.Scan(&input)
	fmt.Println("=============================")
	result := fizzBuzz(input)
	for _, v := range result {
		fmt.Println(v)
	}
}
