package web

import (
	"net/http"
	"tv-search/internal/web/components"

	"github.com/starfederation/datastar-go/datastar"
	"go.uber.org/zap"
)

// Search is called by Datastar on every (debounced) keystroke.
func (h *Handlers) Search(w http.ResponseWriter, r *http.Request) {
	var sig struct {
		Q string `json:"q"`
	}
	if err := datastar.ReadSignals(r, &sig); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	events, err := h.svc.Search(r.Context(), sig.Q, 100)

	var component datastar.TemplComponent
	if err != nil {
		h.log.Error("search", zap.String("q", sig.Q), zap.Error(err))
		component = components.Error(err.Error())
	} else {
		component = components.Results(events, sig.Q)
	}

	sse := datastar.NewSSE(w, r)
	if err := sse.PatchElementTempl(component); err != nil {
		h.log.Error("patch", zap.Error(err))
	}
}
