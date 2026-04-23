package main

import (
	"fmt"
	"net/http"

	"golang-api/database"
	"golang-api/handlers"
)

func main() {
	fmt.Println("STEP 1: mulai")

	database.Connect()

	fmt.Println("STEP 2: setelah database")

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("MASUK /users:", r.Method)
		if r.Method == "GET" {
			handlers.GetUsers(w, r)
		} else if r.Method == "POST" {
			handlers.CreateUser(w, r)
		} else {
			http.Error(w, "Method Not Allowed", 405)
		}
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "API is running...")
	})

	http.HandleFunc("/users/get", handlers.GetUserById)

	http.HandleFunc("/users/update", handlers.UpdateUser)

	http.HandleFunc("/users/delete", handlers.DeleteUser)

	fmt.Println("STEP 3: sebelum server jalan")

	fmt.Println("SERVER BERJALAN DI PORT 4001")

	err :=
		http.ListenAndServe("127.0.0.1:4001", nil)
	fmt.Println("ERROR SERVER", err)
}
