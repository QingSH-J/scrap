package scrap

import (
	"fmt"
	"io"
	"net/http"
)

type Scraper interface {
	FetchRedditPosts(subreddit string, limit int) ([]byte, error)
}

type scraper struct {
	client *http.Client
}

func NewScraper(client *http.Client) Scraper {
	return &scraper{client: client}
}

func (s *scraper) FetchRedditPosts(subreddit string, limit int) ([]byte, error) {
	url := fmt.Sprintf("https://www.reddit.com/r/%s.json?limit=%d&t=all", subreddit, limit)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch posts: status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}
