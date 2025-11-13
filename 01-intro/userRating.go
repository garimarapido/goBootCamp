package main

import (
	"errors"
	"fmt"
)

type Rating struct {
	RatingID string
	UserID   string
	Score    int
	Comment  string
}

type Product struct {
	ProductID string
	Name      string
	Category  string
	Ratings   []Rating
}

var products = make(map[string]*Product)

func AddProduct(productID, name, category string) {
	if _, exists := products[productID]; !exists {
		products[productID] = &Product{
			ProductID: productID,
			Name:      name,
			Category:  category,
			Ratings:   []Rating{},
		}
		fmt.Printf("Product added: %s (%s)\n", name, category)
	}
}

func AddRating(productID, ratingID, userID string, score int, comment string) error {
	if score <= 0 || score > 5 {
		return errors.New("rating must be between 1 and 5")
	}

	product, exists := products[productID]
	if !exists {
		return errors.New("product not found")
	}

	product.Ratings = append(product.Ratings, Rating{
		RatingID: ratingID,
		UserID:   userID,
		Score:    score,
		Comment:  comment,
	})

	fmt.Printf(" Added rating %d for %s by %s\n", score, product.Name, userID)
	return nil
}

func GetProductRatingInfo(productID string) ([]Rating, error) {
	product, exists := products[productID]
	if !exists {
		return nil, errors.New("product not found")
	}
	return product.Ratings, nil
}

func GetAverageRating(productID string) (float64, error) {
	ratings, err := GetProductRatingInfo(productID)
	if err != nil {
		return 0, err
	}

	if len(ratings) == 0 {
		return 0, nil
	}

	total := 0
	for _, r := range ratings {
		total += r.Score
	}
	return float64(total) / float64(len(ratings)), nil
}

func ListProducts() []Product {
	list := []Product{}
	for _, p := range products {
		list = append(list, *p)
	}
	return list
}
