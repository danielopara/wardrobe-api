package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/danielopara/wardrobe-api/internal/auth"
	"github.com/danielopara/wardrobe-api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type credentials struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

func (h *Handler) Register(c *gin.Context) {
	var req credentials
	err := c.ShouldBindJSON(&req)
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid_input",
			"A valid email and a password of 8-72 characters are required")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "server_error", "Could not create account")
		return
	}
	user := models.User{
		Email:        strings.ToLower(strings.TrimSpace(req.Email)),
		PasswordHash: string(hash),
	}
	err = h.DB.Create(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			respondError(c, http.StatusConflict, "email_taken", "An account with this email has been taken")
			return
		}

		respondError(c, http.StatusInternalServerError, "server_error", "Could not create account")
		return
	}
	h.sendToken(c, http.StatusCreated, user.ID)

}

func (h *Handler) Login(c *gin.Context) {
	var req credentials
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_input", "Email and password are required")
		return
	}

	var user models.User
	err := h.DB.Where("email= ?", strings.ToLower(strings.TrimSpace(req.Email))).First(&user).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		respondError(c, http.StatusInternalServerError, "server_error", "could not sign in")
		return
	}

	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		respondError(c, http.StatusUnauthorized, "invalid_credentials", "Email or password is incorrect")
		return
	}

	h.sendToken(c, http.StatusOK, user.ID)
}

func (h *Handler) Me(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	var user models.User
	if err := h.DB.First(&user, "id=?", userID).Error; err != nil {
		respondError(c, http.StatusNotFound, "not_found", "user not found")
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *Handler) sendToken(c *gin.Context, status int, userID uuid.UUID) {
	token, err := auth.NewToken(userID, h.JWTSecret)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "server_error", "Could not create token")
	}

	c.JSON(status, gin.H{"token": token})
}
