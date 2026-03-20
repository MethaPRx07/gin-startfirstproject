package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	ID          int    `json:"id"`
	UID         string `json:"uid"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Status      string `json:"status"`
	Role        string `json:"role"`
	State       string `json:"state"`
	Section     string `json:"section"`
	SectionID   int    `json:"section_id"`
	IsCEO       bool   `json:"is_ceo"`
	IsBot       bool   `json:"is_bot"`
	jwt.RegisteredClaims
}

func AuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.Response{
				Status:  http.StatusUnauthorized,
				Message: "authorization header is required",
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.Response{
				Status:  http.StatusUnauthorized,
				Message: "invalid authorization format",
			})
			return
		}

		token, err := jwt.ParseWithClaims(parts[1], &Claims{}, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.Response{
				Status:  http.StatusUnauthorized,
				Message: "invalid or expired token",
			})
			return
		}

		claims, ok := token.Claims.(*Claims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.Response{
				Status:  http.StatusUnauthorized,
				Message: "invalid token claims",
			})
			return
		}

		// set ทุก field ที่อาจใช้ใน handler
		c.Set("userID", claims.ID)
		c.Set("email", claims.Email)
		c.Set("username", claims.Username)
		c.Set("displayName", claims.DisplayName)
		c.Set("role", claims.Role)
		c.Set("section", claims.Section)
		c.Set("sectionID", claims.SectionID)
		c.Set("isCEO", claims.IsCEO)
		c.Next()
	}
}

// helper functions ดึงค่าจาก context ใช้ใน handler ทุกตัว

func GetUserID(c *gin.Context) int {
	id, _ := c.Get("userID")
	return id.(int)
}

func GetEmail(c *gin.Context) string {
	email, _ := c.Get("email")
	return email.(string)
}

func GetDisplayName(c *gin.Context) string {
	name, _ := c.Get("displayName")
	return name.(string)
}

func GetRole(c *gin.Context) string {
	role, _ := c.Get("role")
	return role.(string)
}

func GetSectionID(c *gin.Context) int {
	id, _ := c.Get("sectionID")
	return id.(int)
}

func IsCEO(c *gin.Context) bool {
	v, _ := c.Get("isCEO")
	return v.(bool)
}
