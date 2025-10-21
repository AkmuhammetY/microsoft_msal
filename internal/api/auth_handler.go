package api

import (
	"encoding/json"
	"fmt"
	"micrososft_msal/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Home(c *gin.Context) {
	c.Header("Content-Type", "text/html")
	c.String(http.StatusOK, `
	<html>
	<body>
		<h1>Microsoft Login</h1>
		<a href="/login/microsoft">Login with Microsoft</a>
	</body>
	</html>`)
}

func (h *AuthHandler) Login(c *gin.Context) {
	loginUrl, err := h.authService.GetLoginURL()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.Redirect(http.StatusTemporaryRedirect, loginUrl)
}

func (h *AuthHandler) Callback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
	errorParam := c.Query("error")

	if errorParam != "" {
		errorDescription := c.Query("error_description")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             errorParam,
			"error_description": errorDescription,
		})
		return
	}

	if code == "" || state == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing code or state in callback",
		})
		return
	}

	claims, err := h.authService.HandleCallback(code, state)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	prettyJSON, _ := json.MarshalIndent(claims, "", "  ")

	c.Header("Content-Type", "text/html")
	c.String(http.StatusOK, fmt.Sprintf(`
		<html>
		<body>
			<h1>✅ Login Successful!</h1>
			<h2>User Info:</h2>
			<p><strong>Microsoft ID:</strong> %s</p>
			<p><strong>Name:</strong> %s</p>
			<p><strong>Email:</strong> %s</p>
			<p><strong>Tenant ID:</strong> %s</p>
			<hr>
			<h3>All Claims:</h3>
			<pre>%s</pre>
			<br>
			<a href="/">Back</a>
		</body>
		</html>
	`,
		claims["oid"],
		claims["name"],
		claims["preferred_username"],
		claims["tid"],
		string(prettyJSON),
	))
}
