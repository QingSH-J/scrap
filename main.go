package main

import (
	"fmt"
	"net/http"
	"strings"
	"project/internal/scrap"
	"project/internal/service"
)

func main() {
	scraper := scrap.NewScraper(&http.Client{})
	redditService := service.NewRedditService(scraper)

	subreddit := "golang"
	limit := 5

	data, err := redditService.FetchPosts(subreddit, limit)
	if err != nil {
		fmt.Println("Error fetching posts:", err)
		return
	}


	fmt.Printf("\n=== Reddit Posts from r/%s ===\n\n", subreddit)
	
	for i, post := range data {
		fmt.Printf("Post %d:\n", i+1)
		fmt.Printf("  Title: %s\n", post.Title)
		fmt.Printf("  Author: %s\n", post.Author)
		fmt.Printf("  Score: %d\n", post.Score)
		fmt.Printf("  Subreddit: %s\n", post.Subreddit)
		fmt.Printf("  Comments: %d\n", post.NumComments)
		fmt.Printf("  URL: %s\n", post.URL)
		if post.SelfText != "" {
			// Truncate long self text
			selfText := post.SelfText
			if len(selfText) > 100 {
				selfText = selfText[:100] + "..."
			}
			fmt.Printf("  Content: %s\n", selfText)
		}
		fmt.Println("  " + strings.Repeat("-", 50))
	}
}
