package main

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/0xgeorgeassaad/Weighn/internal/auth"
	"github.com/0xgeorgeassaad/Weighn/internal/database"
)

func (cfg *apiConfig) handleRefreshToken(w http.ResponseWriter, req *http.Request) {
	refreshTokenString, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error(), err)
		return
	}
	refreshToken, err := cfg.db.GetRefreshToken(req.Context(), refreshTokenString)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error(), err)
		return
	}
	if time.Now().After(refreshToken.ExpiresAt) || refreshToken.RevokedAt.Valid {
		respondWithError(w, http.StatusUnauthorized, "token expired or revoked.", err)
		return
	}

	JWTToken, err := auth.MakeJWT(refreshToken.UserID, cfg.JWTSecret, time.Duration(1)*time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to generate token, try again.", err)
		return
	}
	respondWithJSON(w, http.StatusOK, struct {
		Token string `json:"token"`
	}{
		Token: JWTToken,
	})
}

func (cfg *apiConfig) handleRevokeToken(w http.ResponseWriter, req *http.Request) {
	refreshTokenString, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error(), err)
		return
	}
	now := time.Now().UTC()
	err = cfg.db.UpdateRefreshToken(req.Context(), database.UpdateRefreshTokenParams{
		Token:     refreshTokenString,
		UpdatedAt: now,
		RevokedAt: sql.NullTime{Time: now, Valid: true},
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Database down. Revoking token was unsucessful", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
