package middlewares

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"
	"uits_swe/configs"

	"github.com/gin-gonic/gin"
)

// AuthDetails struct-ti token validate korar por paoya user-er tottho (ID o Role) dhore rakhe
type AuthDetails struct {
	UserID string `json:"userId"`
	Role   string `json:"role"`
}

// getAuthDetailsFromToken function-ti Node.js service-ke call kore user-er ID o Role ber kore ane
func getAuthDetailsFromToken(authHeader string) (*AuthDetails, error) {
	// Step 1: Check korun amra ki "testing" mode-e achi kina.
	envMode := configs.EnvConfig("ENV_MODE")
	if envMode == "testing" || envMode == "development" {
		log.Println("--- RUNNING IN TEST MODE: Using mock Admin user ---")
		// Testing-er shomoy amra ekta mock admin user ferot debo
		// Apni chaile "role": "user" diyeo test korte paren
		return &AuthDetails{
			UserID: "test_admin_user",
			Role:   "admin",
		}, nil
	}

	// --- Production Mode Logic ---
	if authHeader == "" {
		return nil, errors.New("authorization header is required")
	}

	nodeAuthURL := configs.EnvConfig("NODE_AUTH_SERVICE_URL")
	if nodeAuthURL == "" {
		return nil, errors.New("auth service is not configured")
	}

	req, _ := http.NewRequest("POST", nodeAuthURL, nil)
	req.Header.Set("Authorization", authHeader)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error contacting auth service: %v", err)
		return nil, errors.New("could not connect to authentication service")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("invalid token or authorization failed")
	}

	body, _ := io.ReadAll(resp.Body)
	var authDetails AuthDetails
	if err := json.Unmarshal(body, &authDetails); err != nil {
		return nil, errors.New("failed to parse auth response")
	}

	if authDetails.UserID == "" || authDetails.Role == "" {
		return nil, errors.New("auth service did not return complete user details (userID and role)")
	}
	return &authDetails, nil
}

// AuthMiddleware ekta Gin middleware ja prottek request-er token check kore
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		authDetails, err := getAuthDetailsFromToken(authHeader)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort() // Request-ti ekhane theme jabe, poroborti handler call hobe na
			return
		}

		// UserID o Role-ke context-e set kora hocche, jate poroborti handler-gulo egulo bebohar korte pare
		c.Set("userID", authDetails.UserID)
		c.Set("userRole", authDetails.Role)

		c.Next() // Shob thik thakle, poroborti handler-ke call korte deya hocche
	}
}

// AdminMiddleware check kore user-er role "admin" kina
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// AuthMiddleware theke set kora userRole-ti nin
		userRole, exists := c.Get("userRole")

		// Jodi userRole na thake othoba sheta "admin" na hoy, tahole error din
		if !exists || userRole.(string) != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden: This action requires admin privileges"})
			c.Abort() // Request theme jabe
			return
		}

		// Jodi user admin hoy, tahole poroborti handler-ke call korte din
		c.Next()
	}
}
