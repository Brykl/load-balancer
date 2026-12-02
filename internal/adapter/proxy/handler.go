package proxy

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/Brykl/load-balancer/internal/entity"
)

type ProxyUsecase interface {
	GetTargetByDomain(ctx context.Context, domain string) (url.URL, error)
}

type Handler struct {
	proxyUsecase ProxyUsecase
	log          *slog.Logger
}

func New(proxyUsecase ProxyUsecase, log *slog.Logger) *Handler {
	return &Handler{
		proxyUsecase: proxyUsecase,
		log:          log,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	target, err := h.proxyUsecase.GetTargetByDomain(r.Context(), r.Host)
	if err != nil {
		if errors.Is(err, entity.ErrDomainNotFound) {
			h.log.DebugContext(r.Context(), "domain not found", "host", r.Host)
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}
		h.log.ErrorContext(r.Context(), "resolve backend", "host", r.Host, "error", err)
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		return
	}

	rp := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(&target)
			pr.SetXForwarded()
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			h.log.ErrorContext(r.Context(), "reverse request", "error", err)
			http.Error(w, "Bad Gateway", http.StatusBadGateway)
		},
	}
	rp.ServeHTTP(w, r)
}
