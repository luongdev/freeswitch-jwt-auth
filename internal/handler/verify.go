package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"fsauth/internal/xml"
	"fsauth/pkg/types"
)

const defaultTimeout = 10 * time.Second

type ProviderResolver interface {
	GetProvider(tenantID string) (types.Provider, error)
}

type VerifyHandler struct {
	resolver        ProviderResolver
	defaultProvider types.Provider
	debug           bool
}

func NewVerifyHandler(resolver ProviderResolver, defaultProvider types.Provider, debug bool) *VerifyHandler {
	return &VerifyHandler{
		resolver:        resolver,
		defaultProvider: defaultProvider,
		debug:           debug,
	}
}

func (h *VerifyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/xml")

	user := r.FormValue("sip_auth_username")
	domain := r.FormValue("sip_auth_realm")
	if domain == "" {
		slog.Warn("No sip_auth_realm in form data, returning not found")
		xmlData, _ := xml.GenerateNotFoundXML(h.debug, "Missing sip_auth_realm")
		w.WriteHeader(http.StatusOK)
		w.Write(xmlData)
		return
	}

	tenantID := extractTenantID(r, domain)
	slog.Info("Directory request", "user", user, "domain", domain, "tenant", tenantID, "action", r.FormValue("action"))

	token := r.FormValue("X-Token")
	if token == "" {
		slog.Info("No sip_auth_password in form data, returning not found")
		xmlData, _ := xml.GenerateNotFoundXML(h.debug, "No sip_auth_password provided")
		w.WriteHeader(http.StatusOK)
		w.Write(xmlData)
		return
	}

	provider := h.defaultProvider
	if h.resolver != nil && tenantID != "" {
		p, err := h.resolver.GetProvider(tenantID)
		if err != nil {
			slog.Warn("Failed to get provider for tenant, using default", "tenant", tenantID, "error", err)
		} else {
			provider = p
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), defaultTimeout)
	defer cancel()

	userInfo, err := provider.VerifyToken(ctx, token)
	if err != nil {
		slog.Error("Token verification failed", "error", err)
		xmlData, _ := xml.GenerateNotFoundXML(h.debug, "Token verification failed: "+err.Error())
		w.WriteHeader(http.StatusOK)
		w.Write(xmlData)
		return
	}

	if userInfo.Extension != user {
		slog.Warn("Extension is not match", "user_id", userInfo.UserID, "extension", userInfo.Extension)
		xmlData, _ := xml.GenerateNotFoundXML(h.debug, "User extension is not match")
		w.WriteHeader(http.StatusOK)
		w.Write(xmlData)
		return
	}

	reversePwd := r.FormValue("sip_auth_response")
	if reversePwd == "" {
		reversePwd = time.Now().GoString()
	}

	xmlData, err := xml.GenerateDirectoryXML(userInfo, domain, reversePwd, h.debug)
	if err != nil {
		slog.Error("Failed to generate XML", "error", err)
		xmlData, _ := xml.GenerateNotFoundXML(h.debug, "Internal error")
		w.WriteHeader(http.StatusOK)
		w.Write(xmlData)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(xmlData)
}

func extractTenantID(r *http.Request, domain string) string {
	if tenantID := r.Header.Get("X-Tenant"); tenantID != "" {
		return tenantID
	}

	if domain != "" {
		return domain
	}

	return ""
}
