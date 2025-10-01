package models

type FollowRequest struct {
	FollowingID int `json:"following_id" binding:"required"`
}
