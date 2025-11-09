package main

import "fmt"

type ProductRating struct {
	product string
	rating  int
	comment string
	user    string
}

func main() {

	ratings := []ProductRating{
		{"iPhone", 5, "Excellent", "Ramesh"},
		{"Samsung", 4, "Great", "Suresh"},
		{"Redmi", 3, "Good", "Dinesh"},
		{"OnePlus", 2, "Average", "Pawan"},
		{"Nokia", 1, "Poor", "Ravi"},
	}

	for i, input := range ratings {
		fmt.Printf("\n%d. Product: %s\n   User: %s\n   Rating: %d⭐\n   Comment: %s\n",
			i+1, input.product, input.user, input.rating, input.comment)

		if input.rating < 1 || input.rating > 5 {
			fmt.Println("Invalid rating detected!")
			continue
		}

		switch input.rating {
		case 5:
			fmt.Println("🌟 Excellent")
		case 4:
			fmt.Println("👍 Great")
		case 3:
			fmt.Println("🙂 Average")
		case 2:
			fmt.Println("😕 Below")
		case 1:
			fmt.Println("👎 Poor")
		default:
			fmt.Println("Invalid rating.")
		}
	}
}
