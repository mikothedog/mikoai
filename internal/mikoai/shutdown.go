package mikoai

import (
	"context"
	"net/http"
)

func (api *API) Shutdown(srv *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), ServerShutdownWait)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		srv.Close()
	}
	if model := api.active.Load(); model != nil {
		api.unloadModel(ctx, *model)
	}
}
