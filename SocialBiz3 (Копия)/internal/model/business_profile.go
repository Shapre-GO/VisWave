package model

// Table business_profiles
type BusinessProfile struct {
	OrgID         int64  `json:"org_id"`
	AvatarUrl     string `json:"avatar_url"`
	Slogan        string `json:"slogan"`
	Bio           string `json:"bio"`
	CountFollower int64  `json:"count_follower"`
	CountPosts    int64  `json:"count_posts"`
}

type ReqUpdateBusinessProfile struct {
	UserID    int64  `json:"-"`
	OrgID     int64  `json:"org_id"`
	AvatarUrl string `json:"avatar_url,omitempty"`
	Slogan    string `json:"slogan,omitempty"`
	Bio       string `json:"bio,omitempty"`
}
