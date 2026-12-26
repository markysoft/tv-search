package web

import (
	"net/http"

	"github.com/starfederation/datastar-go/datastar"
	"go.uber.org/zap"

	"tv-search/internal/web/components"
)

// Search is called by Datastar on every (debounced) keystroke.
func (h *Handlers) Search(w http.ResponseWriter, r *http.Request) {
	var sig struct {
		Q             string `json:"q"`
		Channel       string `json:"channel"`
		SearchSummary bool   `json:"searchSummary"`
	}
	if err := datastar.ReadSignals(r, &sig); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	allEvents, err := h.svc.Search(r.Context(), sig.Q, "", sig.SearchSummary, 100)
	events := allEvents
	if err == nil && sig.Channel != "" {
		// Keep the unfiltered results for channel tags while Tvheadend filters events.
		events, err = h.svc.Search(r.Context(), sig.Q, sig.Channel, sig.SearchSummary, 100)
	}

	var component datastar.TemplComponent
	if err != nil {
		h.log.Error("search", zap.String("q", sig.Q), zap.Error(err))
		component = components.Error(err.Error())
	} else {
		component = components.Results(events, allEvents, sig.Q, sig.Channel)
	}

	sse := datastar.NewSSE(w, r)
	if err := sse.PatchElementTempl(component); err != nil {
		h.log.Error("patch", zap.Error(err))
	}
}
