package main

import "fmt"

type User struct {
	name string
}

type Product struct {
	code, name string
}

type Rating struct {
	product Product
	user    User
	rating  int
	comment string
}

func addRating(ratings []Rating, products map[string]Product, feedback map[int]string) []Rating {
	var code, userName, comment string
	var rating int

	fmt.Println("\nAdd New Rating")
	for code, p := range products {
		fmt.Printf("- %s : %s\n", code, p.name)
	}

	fmt.Print("\nEnter product code: ")
	fmt.Scanln(&code)

	product, exists := products[code]
	if !exists {
		fmt.Println("Invalid product code!")
		return ratings
	}

	fmt.Print("Enter your name: ")
	fmt.Scanln(&userName)

	fmt.Print("Enter rating (1-5): ")
	fmt.Scanln(&rating)

	if rating < 1 || rating > 5 {
		fmt.Println("Invalid rating! Must be between 1–5.")
		return ratings
	}

	fmt.Print("Enter your comment: ")
	fmt.Scanln(&comment)

	newRating := Rating{
		product: product,
		user:    User{name: userName},
		rating:  rating,
		comment: comment,
	}

	ratings = append(ratings, newRating)
	fmt.Printf("\nRating added successfully!\nFeedback: %s\n", feedback[rating])
	return ratings
}

func main() {
	products := map[string]Product{
		"P001": {"P001", "iPhone 15"},
		"P002": {"P002", "Samsung S24"},
		"P003": {"P003", "Redmi Note 13"},
		"P004": {"P004", "OnePlus 12"},
		"P005": {"P005", "Nokia G42"},
	}

	feedback := map[int]string{
		5: "🌟 Excellent",
		4: "👍 Very good",
		3: "🙂 Good",
		2: "😕 Average",
		1: "👎 Poor",
	}

	var ratings []Rating

	ratings = addRating(ratings, products, feedback)

	fmt.Println("\nAll Ratings")
	for _, r := range ratings {
		fmt.Printf("\nProduct: %s\nUser: %s\nRating: %d⭐\nComment: %s\nFeedback: %s\n",
			r.product.name, r.user.name, r.rating, r.comment, feedback[r.rating])
	}
}
