package model

type RedditResponse struct {
	Kind string `json:"kind"`
	Data struct {
		Children []struct {
			Kind string     `json:"kind"`
			Data RedditPost `json:"data"`
		} `json:"children"`
	} `json:"data"`
}

type RedditPost struct {
	ID          string  `json:"id"`               // 文章的唯一 ID
	Title       string  `json:"title"`            // 標題
	Author      string  `json:"author"`           // 作者
	Subreddit   string  `json:"subreddit"`        // 所屬的看板 (Subreddit)
	SelfText    string  `json:"selftext"`         // 文章的內文 (如果是純文字貼文)
	URL         string  `json:"url"`              // 文章指向的連結 (如果是連結貼文)
	Permalink   string  `json:"permalink"`        // 指向這篇文章的 Reddit 相對路徑
	Score       int     `json:"score"`            // 淨讚數 (Upvotes - Downvotes)
	UpvoteRatio float64 `json:"upvote_ratio"`     // 讚的比率
	NumComments int     `json:"num_comments"`     // 留言數
	CreatedUTC  float64 `json:"created_utc"`      // 建立時間 (Unix 時間戳)
	IsVideo     bool    `json:"is_video"`         // 是否為影片
	IsSelf      bool    `json:"is_self"`          // 是否為純文字貼文
	Thumbnail   string  `json:"thumbnail_height"` // 縮圖的 URL
}
