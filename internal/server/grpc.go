package server

import (
	v1 "realworld-gokratos/api/realworld/v1"
	"realworld-gokratos/internal/conf"
	"realworld-gokratos/internal/pkg/auth/jwtx"
	"realworld-gokratos/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/selector"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/golang-jwt/jwt/v5"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(c *conf.Server, realworld *service.RealWorldService, logger log.Logger) *grpc.Server {
	auth := jwtx.Server(
		func(_ *jwt.Token) (any, error) { return []byte(c.GetAuth().GetSecret()), nil },
		// jwtx.WithBearerWord(Bearer),
		jwtx.WithSigningMethod(jwt.SigningMethodHS256),
		jwtx.WithWhiteList(WhiteList),
	)
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			selector.Server(auth).Match(NotApplyList()).Build(),
		),
	}
	if c.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Grpc.Network))
	}
	if c.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Grpc.Addr))
	}
	if c.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.AsDuration()))
	}
	srv := grpc.NewServer(opts...)
	v1.RegisterRealWorldServiceServer(srv, realworld)
	return srv
}
