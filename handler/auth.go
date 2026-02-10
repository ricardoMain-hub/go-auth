package handler

import (
	"net/http"

	"go-auth/model"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

var users = []model.User{}
var idCounter = 1

// ================= REGISTER =================
func Register(c *gin.Context) {
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	// cek email sudah ada
	for _, u := range users {
		if u.Email == input.Email {
			c.JSON(http.StatusBadRequest, gin.H{"error": "email already registered"})
			return
		}
	}

	// hash password
	hashedPassword, _ := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)

	user := model.User{
		ID:       idCounter,
		Name:     input.Name,
		Email:    input.Email,
		Password: string(hashedPassword),
	}

	idCounter++
	users = append(users, user)

	c.JSON(http.StatusCreated, gin.H{
		"message": "register success",
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}

// ================= LOGIN =================
func Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	// cari user
	var user model.User
	found := false

	for _, u := range users {
		if u.Email == input.Email {
			user = u
			found = true
			break
		}
	}

	if !found {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "email or password wrong"})
		return
	}

	// compare password
	err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(input.Password),
	)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "email or password wrong"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "login success",
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}
