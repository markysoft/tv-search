package web

import (
	"net/http"
	"strconv"
	"tv-search/internal/web/components"

	"github.com/starfederation/datastar-go/datastar"
	"go.uber.org/zap"
)

// Record schedules the event named in the path and swaps the button.
func (h *Handlers) Record(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("eventID"), 10, 64)
	if err != nil {
		http.Error(w, "bad event id", http.StatusBadRequest)
		return
	}

	state, msg := "scheduled", ""
	if err := h.svc.Record(r.Context(), id); err != nil {
		h.log.Error("record", zap.Int64("event", id), zap.Error(err))
		state, msg = "failed", err.Error()
	}

	sse := datastar.NewSSE(w, r)
	if err := sse.PatchElementTempl(components.RecordButton(id, state, msg)); err != nil {
		h.log.Error("patch", zap.Error(err))
	}
}
