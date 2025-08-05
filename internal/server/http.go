package server

import (
	v1 "realworld-gokratos/api/realworld/v1"
	"realworld-gokratos/internal/conf"
	"realworld-gokratos/internal/pkg/auth/jwtx"
	"realworld-gokratos/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/selector"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/handlers"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(c *conf.Server, realworld *service.RealWorldService, logger log.Logger) *http.Server {
	auth := jwtx.Server(
		func(_ *jwt.Token) (any, error) { return []byte(c.GetAuth().GetSecret()), nil },
		// jwtx.WithBearerWord(Bearer),
		jwtx.WithSigningMethod(jwt.SigningMethodHS256),
		jwtx.WithWhiteList(WhiteList),
	)
	var opts = []http.ServerOption{
		http.ErrorEncoder(HttpErrorEncoder),
		http.Middleware(
			recovery.Recovery(),
			selector.Server(auth).Match(NotApplyList()).Build(),
		),
		http.Filter(handlers.CORS(
			handlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization"}),
			handlers.AllowedMethods([]string{"GET", "POST", "PUT", "HEAD", "OPTIONS"}),
			handlers.AllowedOrigins([]string{"*"}),
		)),
	}

	if c.Http.Network != "" {
		opts = append(opts, http.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, http.Address(c.Http.Addr))
	}
	if c.Http.Timeout != nil {
		opts = append(opts, http.Timeout(c.Http.Timeout.AsDuration()))
	}
	srv := http.NewServer(opts...)
	v1.RegisterRealWorldServiceHTTPServer(srv, realworld)
	return srv
}
