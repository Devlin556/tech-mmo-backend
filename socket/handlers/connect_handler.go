package handlers

import (
	"context"
	playerdomain "tech-mmo/server/internal/domain/player"
	"tech-mmo/server/internal/domain/snapshot"
	"tech-mmo/server/internal/ecs"
	pb "tech-mmo/server/proto/proto"

	"nhooyr.io/websocket"
)

// HandleConnectRequest processes an incoming ConnectRequest and establishes the player session.
func HandleConnectRequest(
	ctx context.Context,
	conn *websocket.Conn,
	world *ecs.World,
	services Services,
	env *pb.Envelope,
	connPlayerID *ecs.EntityID,
	sessionID string,
	st *SessionState,
) error {
	if err := ValidateToken(ctx, env.GetConnectRequest().GetToken()); err != nil {
		return err
	}
	pid := env.GetConnectRequest().GetPlayerId()
	if pid == "" {
		pid = pseudoID()
	}
	*connPlayerID = world.GetOrCreatePlayerByExternal(pid, func() *ecs.PlayerComponent { return playerdomain.RandomFromContent(services.Content) })
	GlobalHub.SetPlayerID(sessionID, *connPlayerID)
	if err := WritePB(ctx, conn, &pb.Envelope{Payload: &pb.Envelope_ConnectAck{ConnectAck: &pb.ConnectAck{SessionId: sessionID}}}); err != nil {
		return err
	}
	// Send immediate snapshot to bootstrap client UI
	snap := snapshot.BuildServerSnapshot(world, *connPlayerID, st.Tick)
	return WritePB(ctx, conn, &pb.Envelope{Payload: &pb.Envelope_ServerSnapshot{ServerSnapshot: snap}})
}
