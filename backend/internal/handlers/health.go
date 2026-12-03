package handlers

import (
	"context"
	"net/http"
	"os"
	"time"
)

// Health is a liveness probe: it only proves the process answers. It must NOT
// depend on the database, otherwise a database outage would make Swarm kill
// and restart every healthy backend replica. It includes the container
// hostname so that, in a Swarm cluster, repeated calls visibly rotate between
// replicas.
func (a *API) Health(w http.ResponseWriter, _ *http.Request) {
	hostname, _ := os.Hostname()
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "hostname": hostname})
}

// Ready is a readiness probe: it also checks the database connection.
func (a *API) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	hostname, _ := os.Hostname()
	if err := a.DB.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "database unreachable", "hostname": hostname})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready", "hostname": hostname})
}
