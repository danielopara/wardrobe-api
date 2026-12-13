package handlers

import (
	"log"
	"net/http"
	"strings"

	"github.com/danielopara/wardrobe-api/internal/auth"
	"github.com/gin-gonic/gin"
)

func (h *Handler) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		tokenString = strings.TrimSpace(tokenString)
		if !ok || tokenString == "" {
			respondError(c, http.StatusUnauthorized, "unauthorized", "Missing token")
			return
		}

		userID, err := auth.ParseToken(tokenString, h.JWTSecret)
		if err != nil {
			log.Printf("auth: %v", err)
			respondError(c, http.StatusUnauthorized, "unauthorized", "Invalid or expired token")
			return
		}

		c.Set("userID", userID)
		c.Next()
	}
}
