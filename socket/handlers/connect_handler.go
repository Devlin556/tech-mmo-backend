package handlers

import (
	"context"
	playerdomain "tech-mmo/server/internal/domain/player"
	"tech-mmo/server/internal/domain/snapshot"
	"tech-mmo/server/internal/ecs"
	pb "tech-mmo/server/proto/proto"
	auth "tech-mmo/server/socket/handlers/auth"
	"tech-mmo/server/socket/transport"

	"nhooyr.io/websocket"
)

// HandleConnectRequest processes an incoming ConnectRequest and establishes the player session.
func HandleConnectRequest(
	ctx context.Context,
	conn *websocket.Conn,
	world *ecs.World,
	services transport.Services,
	env *pb.Envelope,
	connPlayerID *ecs.EntityID,
	sessionID string,
	tick int64,
) error {
	if err := auth.ValidateToken(ctx, env.GetConnectRequest().GetToken()); err != nil {
		return err
	}
	pid := env.GetConnectRequest().GetPlayerId()
	// If no player ID provided, create a new player with random skills
	if pid == "" {
		// Create new player with generated ID
		player := playerdomain.RandomFromContent(services.Content)
		*connPlayerID = world.CreatePlayerWithExternal(player.PlayerID, player)
	} else {
		// Try to get existing player or create new one
		*connPlayerID = world.GetOrCreatePlayerByExternal(pid, func() *ecs.PlayerComponent { return playerdomain.RandomFromContent(services.Content) })
	}
	if err := transport.WritePB(ctx, conn, &pb.Envelope{Payload: &pb.Envelope_ConnectAck{ConnectAck: &pb.ConnectAck{SessionId: sessionID}}}); err != nil {
		return err
	}
	// Send immediate snapshot to bootstrap client UI
	snap := snapshot.BuildServerSnapshot(world, *connPlayerID, tick)
	return transport.WritePB(ctx, conn, &pb.Envelope{Payload: &pb.Envelope_ServerSnapshot{ServerSnapshot: snap}})
}
