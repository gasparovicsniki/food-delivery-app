package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"food-delivery-app/internal/database"
	"food-delivery-app/internal/models"
	"food-delivery-app/internal/utils"
)

func ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req models.ForgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Email) == "" {
		http.Error(w, `{"message":"invalid email"}`, http.StatusBadRequest)
		return
	}

	var userID int
	err := database.DB.QueryRow("SELECT id FROM users WHERE email=$1", req.Email).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		w.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(w).Encode(map[string]string{"message": "If the email exists, a reset link has been created."})
		if err != nil {
			return
		}
		return
	} else if err != nil {
		http.Error(w, `{"message":"database error"}`, http.StatusInternalServerError)
		return
	}

	token, err := utils.NewToken(32)
	if err != nil {
		http.Error(w, `{"message":"failed to generate token"}`, http.StatusInternalServerError)
		return
	}

	_, err = database.DB.Exec(`
		INSERT INTO password_reset_tokens (user_id, token, expires_at)
		VALUES ($1, $2, $3)`,
		userID, token, time.Now().Add(30*time.Minute))
	if err != nil {
		http.Error(w, `{"message":"failed to save token"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(map[string]string{
		"message": "Reset link created.",
		"token":   token,
	})
	if err != nil {
		return
	}
}

func ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req models.ResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
		strings.TrimSpace(req.Token) == "" || strings.TrimSpace(req.NewPassword) == "" {
		http.Error(w, `{"message":"invalid request"}`, http.StatusBadRequest)
		return
	}

	var userID int
	var expires time.Time
	var used bool
	err := database.DB.QueryRow(`
		SELECT user_id, expires_at, used
		FROM password_reset_tokens WHERE token=$1`, req.Token).
		Scan(&userID, &expires, &used)

	if errors.Is(err, sql.ErrNoRows) || used || time.Now().After(expires) {
		http.Error(w, `{"message":"invalid or expired token"}`, http.StatusBadRequest)
		return
	} else if err != nil {
		http.Error(w, `{"message":"database error"}`, http.StatusInternalServerError)
		return
	}

	hash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		http.Error(w, `{"message":"failed to hash password"}`, http.StatusInternalServerError)
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		http.Error(w, `{"message":"database error"}`, http.StatusInternalServerError)
		return
	}
	defer func(tx *sql.Tx) {
		err := tx.Rollback()
		if err != nil {
			log.Printf("Error: %v", err)
		}
	}(tx)

	if _, err := tx.Exec(`UPDATE users SET password_hash=$1 WHERE id=$2`, hash, userID); err != nil {
		http.Error(w, `{"message":"failed to update password"}`, http.StatusInternalServerError)
		return
	}
	if _, err := tx.Exec(`UPDATE password_reset_tokens SET used=true WHERE token=$1`, req.Token); err != nil {
		http.Error(w, `{"message":"failed to update token"}`, http.StatusInternalServerError)
		return
	}
	if err := tx.Commit(); err != nil {
		http.Error(w, `{"message":"commit failed"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(map[string]string{"message": "Password reset successful"})
	if err != nil {
		return
	}
}
