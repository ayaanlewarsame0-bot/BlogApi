package main

import (
	"blogAPI/database"
	"blogAPI/handlers"
	"blogAPI/middleware"
	"fmt"


	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	database.InitDB()// always open data base first through imported package, call package name.Function
	// routes
	r := mux.NewRouter() // gorilla mux used, allows us to remove http from handle funcs and replace with mux.
	// mux router offers more and better to use than http.


	// Public routes, routes you can access without logging in.
	r.HandleFunc("/register", handlers.RegisterUser)
	r.HandleFunc("/login", handlers.Login)

	// protected routes 
	protectRoutes := r.PathPrefix("/").Subrouter()// subrouter is whats used for protect route
	protectRoutes.Use(middleware.AuthMiddleware) //Use function passes router through middleware e.g passing entire middleware func

	protectRoutes.HandleFunc("/create", handlers.CreatePost)// for a route to protected it must pass the middeware
	//this is done so you may intercept requests. It checks the token. cants access end point withput token, must be logged in 
	//because we are passing this end point through the middleware.

	// start the server
	fmt.Println("Server is running")
	err := http.ListenAndServe(":8081", r)
	if err != nil {
		panic(err)// this error used for listen and serve
	}
}

/* Git version control system. Tool that helps developer keep track of changes
in their code. e.g. github is the google docs of developers.
Allows us to go back to previous version if something breaks and allows multiple people
to work on same project without overwriting each others work. 

Takes snapshot at particular time e.g. make a mistake can go back. 

Also allows a branch that powers the live website. Meshed into main branch once testing done
without breaking anything.
*/
