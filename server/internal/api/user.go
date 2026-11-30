package api

import (
	"log/slog"
	"net/http"
)

func (s *Server) handleListVouchers(w http.ResponseWriter, r *http.Request) {
	userID := ""
	if user := s.currentUser(r); user != nil {
		userID = user.ID
	}

	response, err := s.store.ListVouchers(r.Context(), userID)
	if err != nil {
		slog.Error("versandgutscheine laden", "err", err)
		writeError(w, http.StatusInternalServerError, "Versandgutscheine konnten nicht geladen werden.")
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	user := s.currentUser(r)
	if user == nil {
		writeError(w, http.StatusUnauthorized, "Nicht eingeloggt")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":          user.ID,
		"role":        user.Role,
		"sellerName":  user.SellerName,
		"email":       user.Email,
		"displayName": user.DisplayName,
	})
}
