package web

import (
	"bytes"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/starfederation/datastar-go/datastar"

	"tv-search/internal/search"
	"tv-search/internal/web/components"
)

type Handlers struct {
	svc *search.Service
	log *slog.Logger
}

func NewHandlers(svc *search.Service, log *slog.Logger) *Handlers {
	return &Handlers{svc: svc, log: log}
}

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

	var buf bytes.Buffer
	if err != nil {
		h.log.Error("search", "q", sig.Q, "err", err)
		_ = components.Error(err.Error()).Render(r.Context(), &buf)
	} else {
		_ = components.Results(events, sig.Q).Render(r.Context(), &buf)
	}

	sse := datastar.NewSSE(w, r)
	if err := sse.PatchElements(buf.String()); err != nil {
		h.log.Error("patch", "err", err)
	}
}

// Record schedules the event named in the path and swaps the button.
func (h *Handlers) Record(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("eventID"), 10, 64)
	if err != nil {
		http.Error(w, "bad event id", http.StatusBadRequest)
		return
	}

	state, msg := "scheduled", ""
	if err := h.svc.Record(r.Context(), id); err != nil {
		h.log.Error("record", "event", id, "err", err)
		state, msg = "failed", err.Error()
	}

	var buf bytes.Buffer
	_ = components.RecordButton(id, state, msg).Render(r.Context(), &buf)

	sse := datastar.NewSSE(w, r)
	if err := sse.PatchElements(buf.String()); err != nil {
		h.log.Error("patch", "err", err)
	}
}
