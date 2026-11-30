package server

import (
	"context"

	"vocat/internal/smspolicy"
)

func (s *Server) blockedSMSDestination(ctx context.Context, phone string) (bool, string) {
	return smspolicy.BlockedDestination(ctx, s.store, phone)
}
