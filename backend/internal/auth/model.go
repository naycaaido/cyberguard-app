package auth

import "time"

const cookieName = "session_id"
const lifetime = 24 * time.Hour

type state struct {
	CSRF   string `json:"csrf"`
	UserID int64  `json:"user_id"`
}

type requestState struct {
	token string
	data  state
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type user struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}
