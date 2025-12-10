package handler

import (
	"context"
	"log/slog"
	"net/http"

	"fsauth/internal/xml"
	"fsauth/pkg/types"
)

type VerifyHandler struct {
	provider types.Provider
	debug    bool
}

func NewVerifyHandler(provider types.Provider, debug bool) *VerifyHandler {
	return &VerifyHandler{
		provider: provider,
		debug:    debug,
	}
}

func (h *VerifyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/xml")

	user := r.FormValue("user")
	domain := r.FormValue("domain")
	if domain == "" {
		domain = "default"
	}

	slog.Info("Directory request", "user", user, "domain", domain, "action", r.FormValue("action"))

	token := r.Header.Get("X-Token")
	if token == "" {
		slog.Info("No X-Token header, returning not found")
		xmlData, _ := xml.GenerateNotFoundXML(h.debug, "No X-Token header provided")
		w.WriteHeader(http.StatusOK)
		w.Write(xmlData)
		return
	}

	ctx := context.Background()
	userInfo, err := h.provider.VerifyToken(ctx, token)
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

	xmlData, err := xml.GenerateDirectoryXML(userInfo, domain, token, h.debug)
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
