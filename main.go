package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

var db *sql.DB

// APIResponse defines the consistent response structure
type APIResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// sendJSONResponse is a helper to send consistent JSON responses
func sendJSONResponse(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(APIResponse{Message: message, Data: data})
}

func main() {
	db = ConnectDB()
	defer db.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		sendJSONResponse(w, http.StatusOK, "welcome to Go API", nil)
	})

	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			users, err := GetAllUsers(db)
			if err != nil {
				sendJSONResponse(w, http.StatusInternalServerError, "Failed to retrieve users", nil)
				return
			}
			sendJSONResponse(w, http.StatusOK, "Users retrieved successfully", users)
		case "POST":
			var u User
			if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
				sendJSONResponse(w, http.StatusBadRequest, "Invalid request payload", nil)
				return
			}

			// Validation
			if u.Name == "" {
				sendJSONResponse(w, http.StatusBadRequest, "Name is required", nil)
				return
			}
			if u.Email == "" {
				sendJSONResponse(w, http.StatusBadRequest, "Email is required", nil)
				return
			}

			if err := CreateUser(db, u); err != nil {
				// Check for unique constraint violation for email
				if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
					sendJSONResponse(w, http.StatusConflict, "Email already exists", nil)
					return
				}
				sendJSONResponse(w, http.StatusInternalServerError, "Failed to create user", nil)
				return
			}
			sendJSONResponse(w, http.StatusCreated, "User created successfully", nil)
		}
	})

	// Handler for updating and soft deleting users
	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/users/")
		if id == "" {
			http.NotFound(w, r)
			return
		}

		// Validate ID format, even if we pass it as string to DB functions
		if _, err := strconv.Atoi(id); err != nil {
			sendJSONResponse(w, http.StatusBadRequest, "Invalid user ID format", nil)
			return
		}

		switch r.Method {
		case "GET": // New: Get user by ID
			user, err := GetUserByID(db, id)
			if err != nil {
				if err == sql.ErrNoRows {
					sendJSONResponse(w, http.StatusNotFound, "User not found", nil)
				} else {
					sendJSONResponse(w, http.StatusInternalServerError, "Failed to retrieve user", nil)
				}
				return
			}
			sendJSONResponse(w, http.StatusOK, "User retrieved successfully", user)
		case "PUT":
			var u User
			if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
				sendJSONResponse(w, http.StatusBadRequest, "Invalid request payload", nil)
				return
			}

			// Validation
			if u.Name == "" {
				sendJSONResponse(w, http.StatusBadRequest, "Name is required", nil)
				return
			}
			if u.Email == "" {
				sendJSONResponse(w, http.StatusBadRequest, "Email is required", nil)
				return
			}

			// Check if user exists and is not soft-deleted before updating
			_, err := GetUserByID(db, id)
			if err != nil {
				if err == sql.ErrNoRows {
					sendJSONResponse(w, http.StatusNotFound, "User not found or already deleted", nil)
				} else {
					sendJSONResponse(w, http.StatusInternalServerError, "Failed to check user existence", nil)
				}
				return
			}

			if err := UpdateUser(db, id, u); err != nil {
				if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
					sendJSONResponse(w, http.StatusConflict, "Email already exists for another user", nil)
					return
				}
				sendJSONResponse(w, http.StatusInternalServerError, "Failed to update user", nil)
				return
			}
			sendJSONResponse(w, http.StatusOK, "User updated successfully", nil)
		case "DELETE":
			// Check if user exists and is not already soft-deleted
			_, err := GetUserByID(db, id)
			if err != nil {
				if err == sql.ErrNoRows {
					sendJSONResponse(w, http.StatusNotFound, "User not found or already deleted", nil)
				} else {
					sendJSONResponse(w, http.StatusInternalServerError, "Failed to check user existence", nil)
				}
				return
			}
			if err := SoftDeleteUser(db, id); err != nil {
				sendJSONResponse(w, http.StatusInternalServerError, "Failed to soft delete user", nil)
				return
			}
			sendJSONResponse(w, http.StatusOK, "User soft deleted successfully", nil)
		}
	})

	http.ListenAndServe(":8080", mux)
}
