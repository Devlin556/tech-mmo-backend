## Server structure (refactored)

- internal/
  - bootstrap/: DB snapshot bootstrap into ECS world
  - config/, content/: configuration and game content loading
  - domain/
    - player/: view builders, factories
    - project/: services (Create/Start/Pause/Resume), summaries, stages
    - content/: content view builder
    - snapshot/: server snapshot builder
  - ecs/: minimal ECS world and components
  - persistence/: GORM models and snapshot persister
  - server/httpserver/: HTTP router wiring (mux)
  - sim/: engine and loop, systems registry
  - systems/
    - development/: progress system
- socket/
  - transport/: shared Services and WritePB
  - handlers/
    - auth/: token validation
    - session/: ws handler, hub, broadcaster
    - projects/: create, list, pause/resume, start
    - content/: content handler

Entry point: `server/main.go`

Run:
- configure `config.yaml` and optionally `PostgresDSN`
- `go run ./server`


