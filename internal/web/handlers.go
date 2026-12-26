package web

import (
	"go.uber.org/zap"

	"tv-search/internal/search"
)

type Handlers struct {
	svc *search.Service
	log *zap.Logger
}

func NewHandlers(svc *search.Service, log *zap.Logger) *Handlers {
	return &Handlers{svc: svc, log: log}
}
