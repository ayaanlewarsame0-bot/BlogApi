package models

import (
	"gorm.io/gorm" 
)

type User struct {
	gorm.Model // need to go mod init to keep track of dependencies. Also needed to use Gorm.
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"` // format needed to pass struct, why we sue json.
}

type Post struct {
	gorm.Model
	Title  string `json:"title"`
	Body   string `json:"body"`
	UserID uint   `json:"user_id"`//User ID tells you who this post belongs to.
}

/* the structure behind what im doing. Starting point is to describe structs.


*/
