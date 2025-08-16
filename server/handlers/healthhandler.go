package handlers

import (
	"net/http"

	"github.com/cpamp/go-mcp/server/utils"
)

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	utils.SendJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
