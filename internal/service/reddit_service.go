package service

import (
	"project/internal/model"
	"project/internal/scrap"
)

type RedditService interface {
	FetchPosts(subreddit string, limit int) ([]model.RedditPost, error)
}

type redditService struct {
	scraper scrap.Scraper
}

func NewRedditService(scraper scrap.Scraper) RedditService {
	return &redditService{scraper: scraper}
}

func (r *redditService) FetchPosts(subreddit string, limit int) ([]model.RedditPost, error) {
	data, err := r.scraper.FetchRedditPosts(subreddit, limit)
	if err != nil {
		return nil, err
	}
	posts, err := scrap.ParseRedditResponse(data)
	if err != nil {
		return nil, err
	}
	return posts, nil
}
