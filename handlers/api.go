package handlers

import (
	"blogAPI/database"
	"blogAPI/middleware"
	"blogAPI/models"
	"blogAPI/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	// collect the details of the user as request body
	var req *models.User// declare variable to hold userID once made
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// check if the user already exist
	var user models.User
	err = database.Db.Where("email = ?", req.Email).First(&user).Error//. error used at this instance ignore gorms error type.
	if err == nil {
		http.Error(w, "user already exists", http.StatusBadRequest)
		return //this err used for *w funcs. We use the == for this process as it already exists and func works.
	}

	// Hash the password, algorithm converts password into random string of characters.
	HashPassword, err := utils.HashPassword(req.Password) // call from utils where the hash password is.
	if err != nil {
		http.Error(w, "unable to hash password", http.StatusBadRequest)
		return
	}

	req.Password = HashPassword // replace reuqested password to hash password

	// add the user to the database, add the new registered user
	err = database.Db.Create(&req).Error
	if err != nil {
		http.Error(w, "unable to create user", http.StatusBadRequest)
		return
	}

	// send a response e.g succesful registration
	w.WriteHeader(http.StatusOK)
}

func Login(w http.ResponseWriter, r *http.Request) {
	// decode the request the request body
	var login models.User// this object has email and password
	err := json.NewDecoder(r.Body).Decode(&login)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// check if the user exists
	var user models.User
	err = database.Db.Where("email = ?", login.Email).First(&user).Error // searching for email directly in db
	if err != nil {
		http.Error(w, "this user does not exist", http.StatusBadRequest)
		return
	}

	// check if password matches what we have in our database
	err = utils.ComparePassword(login.Password, user.Password)//login.Password plain password user.Password is the hash password
	if err != nil {
		http.Error(w, "invalid password", http.StatusBadRequest)
		return
	}

	// uint ---> int ---> string.

	idStr := strconv.Itoa(int(user.ID))//converts uint user ID to string

	// generating a token
	token, err := middleware.GenerateJWT(idStr)// generatejwt takes in userID
	if err != nil {
		http.Error(w, "unable to generate token", http.StatusInternalServerError)
		return // withoput return it would still generate token even when login details are wrong.
	}

	// send a response
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(token)//return token in json format
}

func CreatePost(w http.ResponseWriter, r *http.Request) {
	// decode the request body
	var post models.Post
	err := json.NewDecoder(r.Body).Decode(&post)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	idStr := r.URL.Query().Get("user_id")
	if idStr == "" {
		http.Error(w, "user ID is required", http.StatusBadRequest)
		return
	}

	idInt, err := strconv.Atoi(idStr) // converting to int
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	post.UserID = uint(idInt) // assign user into field

	err = database.Db.Create(&post).Error
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "Post created successfully")
}
