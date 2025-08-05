package jwtx

import (
	"context"
	"strconv"
)

func ExtractUserIdFromContext(ctx context.Context) uint {
	claims, ok := FromContext(ctx)
	if !ok {
		return 0
	}
	str, err := claims.GetSubject()
	if err != nil {
		return 0
	}
	userId, err := strconv.ParseUint(str, 10, 32)
	if err != nil {
		return 0
	}
	return uint(userId)
}
