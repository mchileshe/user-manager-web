package handlers

import (
	"net/http"
	"time"
	"user-manager/db"
	"user-manager/models"

	"github.com/labstack/echo/v4"
)

type UserForm struct {
	Name  string `form:"name" validate:"required"`
	Email string `form:"email" validate:"required,email"`
}

func ShowUsers(c echo.Context) error {
	rows, err := db.DB.Query("SELECT id, name, email, created_at FROM users ORDER BY id")
	if err != nil {
		return c.String(http.StatusInternalServerError, "Database error")
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		var createdAt string // PostgreSQL timestamp
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &createdAt); err != nil {
			return c.String(http.StatusInternalServerError, "Scan error")
		}
		// Simple string → time conversion (you can improve this)
		// For now we'll keep it as string for display
		u.CreatedAt, _ = time.Parse("2006-01-02T15:04:05Z", createdAt)
		users = append(users, u)
	}

	return c.Render(http.StatusOK, "index.html", map[string]interface{}{
		"Users": users,
	})
}

func AddUser(c echo.Context) error {
	form := new(UserForm)
	if err := c.Bind(form); err != nil {
		return c.String(http.StatusBadRequest, "Invalid form")
	}

	// Very basic validation
	if form.Name == "" || form.Email == "" {
		return c.String(http.StatusBadRequest, "Name and email required")
	}

	query := `
		INSERT INTO users (name, email)
		VALUES ($1, $2)
		RETURNING id
	`

	var newID int
	err := db.DB.QueryRow(query, form.Name, form.Email).Scan(&newID)
	if err != nil {
		return c.String(http.StatusInternalServerError, "Failed to add user")
	}

	// Redirect back to list (PRG pattern)
	return c.Redirect(http.StatusSeeOther, "/")
}
