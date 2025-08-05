package server

import (
	stdhttp "net/http"
	"realworld-gokratos/internal/server/errs"

	"github.com/go-kratos/kratos/v2/transport/http"
)

func HttpErrorEncoder(w stdhttp.ResponseWriter, r *stdhttp.Request, err error) {
	e := errs.FromError(err)
	codec, _ := http.CodecForRequest(r, "Accept")
	body, err := codec.Marshal(e)
	if err != nil {
		w.WriteHeader(stdhttp.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/"+codec.Name())
	w.WriteHeader(e.Code)
	_, _ = w.Write(body)
}
