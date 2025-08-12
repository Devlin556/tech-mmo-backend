package httpserver

import (
	"net/http"
	"tech-mmo/server/internal/ecs"
	"tech-mmo/server/internal/sim"
	session "tech-mmo/server/socket/handlers/session"
	"tech-mmo/server/socket/transport"
)

// NewMux wires HTTP routes for the server.
func NewMux(world *ecs.World, engine *sim.Engine, services transport.Services) *http.ServeMux {
	mux := http.NewServeMux()
	// Static client (for convenience in dev)
	mux.Handle("/", http.FileServer(http.Dir("../web")))
	// WebSocket endpoint
	mux.HandleFunc("/ws", session.MakeWSHandler(world, engine, services))
	return mux
}
