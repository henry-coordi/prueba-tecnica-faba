package domain

type TweetRepository interface {
	Create(tweet *Tweet) error
	GetByID(id string) (*Tweet, error)
	GetByUserIDs(userIDs []string, limit int) ([]*Tweet, error)
	GetByUserID(userID string, limit int) ([]*Tweet, error)
}

type FollowRepository interface {
	Follow(followerID, followingID string) error
	Unfollow(followerID, followingID string) error
	GetFollowing(userID string) ([]string, error)
	IsFollowing(followerID, followingID string) (bool, error)
}