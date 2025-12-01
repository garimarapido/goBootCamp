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

//
//func main() {
//	fmt.Println(" Electronic Product Rating")
//
//	AddProduct("P001", "iPhone 15", "Smartphone")
//	AddProduct("P002", "MacBook Air M3", "Laptop")
//	AddProduct("P003", "Samsung S24", "Smartphone")
//
//	AddRating("P001", fmt.Sprintf("R-%d", time.Now().UnixNano()), "U001", 5, "Excellent")
//	AddRating("P001", fmt.Sprintf("R-%d", time.Now().UnixNano()), "U002", 4, "Very good")
//	AddRating("P002", fmt.Sprintf("R-%d", time.Now().UnixNano()), "U003", 5, "Good")
//	AddRating("P003", fmt.Sprintf("R-%d", time.Now().UnixNano()), "U004", 3, "poor")
//
//	fmt.Println("\n Product Ratings Summary:")
//	for _, p := range ListProducts() {
//		avg, _ := GetAverageRating(p.ProductID)
//		fmt.Printf("\n %s (%s)\n", p.Name, p.Category)
//		fmt.Printf("Average Rating: %.2f ★\n", avg)
//		fmt.Println("User Comments:")
//		for _, r := range p.Ratings {
//			fmt.Printf(" - %s: %d ★ — %s\n", r.UserID, r.Score, r.Comment)
//		}
//	}

package main

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

func checkSite(ctx context.Context, url string, resultChan chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		resultChan <- fmt.Sprintf(" %s -> DOWN (Request Error)", url)
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		resultChan <- fmt.Sprintf(" %s -> DOWN (Network Error)", url)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		resultChan <- fmt.Sprintf(" %s -> UP", url)
	} else {
		resultChan <- fmt.Sprintf(" %s -> DOWN (Status %d)", url, resp.StatusCode)
	}
}

func printer(resultChan <-chan string, doneChan chan<- bool) {
	fmt.Println("printer started ")
	for r := range resultChan {

		fmt.Println(" in printer", r)
	}
	doneChan <- true
}

func main() {

	urls := []string{
		"https://gdg.community.dev/gdg-cochin/",
		"https://golang.org",
		"https://httpstat.us/500",
		"https://www.google.com/",
		"https://www.facebook.com/",
		"https://www.twitter.com/",
		"https://www.instagram.com/",
		"https://site-not-present.io",
		"https://www.youtube.com/",
		"https://www.linkedin.com/",
		"https://www.github.com/",
		"https://www.stackoverflow.com/",
		"https://www.reddit.com/",
	}

	resultChan := make(chan string)
	doneChan := make(chan bool)

	var wg sync.WaitGroup

	go printer(resultChan, doneChan)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for idx, url := range urls {
		wg.Add(1)
		fmt.Println(" checking status of: ", url)
		if idx > 5 {
			time.Sleep(20 * time.Second)
			fmt.Println(" Sleep completed ")
		}
		go checkSite(ctx, url, resultChan, &wg)
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	<-doneChan

	fmt.Println("\nAll checks completed!")
}
