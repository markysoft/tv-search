package web

import (
	"net/http"

	"github.com/starfederation/datastar-go/datastar"
	"go.uber.org/zap"

	"tv-search/internal/tvh"
	"tv-search/internal/web/components"
)

// Search is called by Datastar on every (debounced) keystroke.
func (h *Handlers) Search(w http.ResponseWriter, r *http.Request) {
	var sig struct {
		Q       string `json:"q"`
		Channel string `json:"channel"`
	}
	if err := datastar.ReadSignals(r, &sig); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	events, err := h.svc.Search(r.Context(), sig.Q, 100)
	allEvents := events
	if err == nil && sig.Channel != "" {
		events = make([]tvh.Event, 0, len(allEvents))
		for _, event := range allEvents {
			if event.ChannelUUID == sig.Channel {
				events = append(events, event)
			}
		}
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
