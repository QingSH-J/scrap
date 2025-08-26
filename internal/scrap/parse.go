package scrap

import (
	"encoding/json"
	"project/internal/model"
)

func ParseRedditResponse(jsondata []byte) ([]model.RedditPost, error) {
	var response model.RedditResponse
	err := json.Unmarshal(jsondata, &response)
	if err != nil {
		return nil, err
	}

	posts := []model.RedditPost{}
	for _, child := range response.Data.Children {
		posts = append(posts, child.Data)
	}

	return posts, nil
}
