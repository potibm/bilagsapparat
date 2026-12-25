package hub

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/potibm/bilagsapparat/internal/app/domain"
)

// handleGetMe returns the caller's identity and role, as resolved by the auth middleware.
func handleGetMe(c *gin.Context) {
	identity, ok := domain.IdentityFromContext(c.Request.Context())
	if !ok {
		respondWithUnauthorizedProblem(c, "authentication required")

		return
	}

	c.JSON(http.StatusOK, identity)
}
