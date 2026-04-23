package handlers

import (
	"encoding/json"
	"net/http"

	"golang-api/database"
	"golang-api/models"
)

// CREATE USER
func CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User

	//DECODE JSON dari Request
	err :=
		json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	//Insert ke data
	result, err := database.DB.Exec("INSERT INTO users (name, email) VALUES (?, ?)",
		user.Name, user.Email,
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	// Ambil ID terakhir
	id, _ := result.LastInsertId()
	user.ID = int(id)

	// Response JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)

}

// GET USERS
func GetUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query("SELECT id, name, email FROM users")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var users []models.User

	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Name, &user.Email)
		if err != nil {
			continue
		}

		users = append(users, user)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// Get User By ID
func GetUserById(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	var user models.User

	err := database.DB.QueryRow("SELECT id, name, email from users WHERE id = ?",
		id).Scan(&user.ID, &user.Name, &user.Email)

	if err != nil {
		http.Error(w, "User not Found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// Update User
func UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	var user models.User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err = database.DB.Exec(
		"UPDATE users SET name = ?, email = ? WHERE id = ?",
		user.Name, user.Email, id,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	user.ID = 0 // optional cleanup

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "user updated successfully",
	})
}

// Delete Users
func DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	_, err := database.DB.Exec(
		"DELETE FROM users WHERE id = ?",
		id,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "user deleted successfully",
	})
}
