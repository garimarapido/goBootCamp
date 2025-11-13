package main

import (
	"fmt"
	"time"
)

//type User struct {
//	name string
//}
//
//type Product struct {
//	code, name string
//}
//
//type Rating struct {
//	product Product
//	user    User
//	rating  int
//	comment string
//}
//
//func addRating(ratings []Rating, products map[string]Product, feedback map[int]string) []Rating {
//	var code, userName, comment string
//	var rating int
//
//	fmt.Println("\nAdd New Rating")
//	for code, p := range products {
//		fmt.Printf("- %s : %s\n", code, p.name)
//	}
//
//	fmt.Print("\nEnter product code: ")
//	fmt.Scanln(&code)
//
//	product, exists := products[code]
//	if !exists {
//		fmt.Println("Invalid product code!")
//		return ratings
//	}
//
//	fmt.Print("Enter your name: ")
//	fmt.Scanln(&userName)
//
//	fmt.Print("Enter rating (1-5): ")
//	fmt.Scanln(&rating)
//
//	if rating < 1 || rating > 5 {
//		fmt.Println("Invalid rating! Must be between 1–5.")
//		return ratings
//	}
//
//	fmt.Print("Enter your comment: ")
//	fmt.Scanln(&comment)
//
//	newRating := Rating{
//		product: product,
//		user:    User{name: userName},
//		rating:  rating,
//		comment: comment,
//	}
//
//	ratings = append(ratings, newRating)
//	fmt.Printf("\nRating added successfully!\nFeedback: %s\n", feedback[rating])
//	return ratings
//}

func main() {
	fmt.Println(" Electronic Product Rating")

	AddProduct("P001", "iPhone 15", "Smartphone")
	AddProduct("P002", "MacBook Air M3", "Laptop")
	AddProduct("P003", "Samsung S24", "Smartphone")

	AddRating("P001", fmt.Sprintf("R-%d", time.Now().UnixNano()), "U001", 5, "Excellent")
	AddRating("P001", fmt.Sprintf("R-%d", time.Now().UnixNano()), "U002", 4, "Very good")
	AddRating("P002", fmt.Sprintf("R-%d", time.Now().UnixNano()), "U003", 5, "Good")
	AddRating("P003", fmt.Sprintf("R-%d", time.Now().UnixNano()), "U004", 3, "poor")

	fmt.Println("\n Product Ratings Summary:")
	for _, p := range ListProducts() {
		avg, _ := GetAverageRating(p.ProductID)
		fmt.Printf("\n %s (%s)\n", p.Name, p.Category)
		fmt.Printf("Average Rating: %.2f ★\n", avg)
		fmt.Println("User Comments:")
		for _, r := range p.Ratings {
			fmt.Printf(" - %s: %d ★ — %s\n", r.UserID, r.Score, r.Comment)
		}
	}
}
