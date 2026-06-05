package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/0xgeorgeassaad/Weighn/internal/api"
	"github.com/0xgeorgeassaad/Weighn/internal/auth"
	"github.com/0xgeorgeassaad/Weighn/internal/database"
	"github.com/google/uuid"
)

func removeProfanity(profaneWords []string, text string) string {
	bad := make(map[string]struct{})
	for _, w := range profaneWords {
		bad[strings.ToLower(w)] = struct{}{}
	}

	words := strings.Split(text, " ")
	newWords := []string{}
	for _, word := range words {
		if _, found := bad[strings.ToLower(word)]; found {
			newWords = append(newWords, "****")
		} else {
			newWords = append(newWords, word)
		}
	}
	return strings.Join(newWords, " ")
}

func (cfg *apiConfig) handleCreateWeighn(w http.ResponseWriter, req *http.Request) {
	type parameters struct {
		Body   string    `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}

	decoder := json.NewDecoder(req.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}

	JWTToken, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error(), err)
		return
	}

	userID, err := auth.ValidateJWT(JWTToken, cfg.JWTSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error(), err)
		return
	}

	const maxChirpLength = 140
	if len(params.Body) > maxChirpLength {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long", nil)
		return
	}
	profaneWords := []string{"darn", "heck", "crud", "jerk", "idiot"}
	cleanedBody := removeProfanity(profaneWords, params.Body)

	createdWeighn, err := cfg.db.CreateWeighn(req.Context(), database.CreateWeighnParams{
		Body:      cleanedBody,
		UserID:    userID,
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Database down, Weighn creation failed", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, api.NewWeighnResponse(createdWeighn))
}

func (cfg *apiConfig) handleGetWeighns(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	authorIDParam := req.URL.Query().Get("author_id")
	orderParam := req.URL.Query().Get("sort")
	listerWeighns := cfg.db.ListWeighnsByCreatedAtAsc
	listerWeighnsByUserID := cfg.db.ListWeighnsByUserIDCreatedAtAsc

	if orderParam == "desc" {
		listerWeighns = cfg.db.ListWeighnsByCreatedAtDesc
		listerWeighnsByUserID = cfg.db.ListWeighnsByUserIDCreatedAtDesc
	}

	var (
		weighns []database.Weighn
		err     error
	)
	if authorIDParam == "" {
		weighns, err = listerWeighns(ctx)
	} else {
		authorID, parseErr := uuid.Parse(authorIDParam)
		if parseErr != nil {
			respondWithError(w, http.StatusBadRequest, "Not a valid UUID", parseErr)
			return
		}
		weighns, err = listerWeighnsByUserID(ctx, authorID)
	}

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Database down, Weighn retrieval failed", err)
		return
	}
	weighnResponses := make([]api.WeighnResponse, 0, len(weighns))
	for _, weighn := range weighns {
		weighnResponses = append(weighnResponses, api.NewWeighnResponse(weighn))
	}
	respondWithJSON(w, http.StatusOK, weighnResponses)
}

func (cfg *apiConfig) handleGetWeighn(w http.ResponseWriter, req *http.Request) {
	weighnID, err := uuid.Parse(req.PathValue("weighnID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Not a valid UUID", err)
		return
	}

	weighn, err := cfg.db.GetWeighn(req.Context(), weighnID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "Weighn not found", err)
			return
		}
		respondWithError(w, http.StatusInternalServerError,
			"Database error, Weighn retrieval failed", err)
		return
	}
	respondWithJSON(w, http.StatusOK, api.NewWeighnResponse(weighn))
}

func (cfg *apiConfig) handleDeleteWeighn(w http.ResponseWriter, req *http.Request) {
	JWTToken, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error(), err)
		return
	}

	userID, err := auth.ValidateJWT(JWTToken, cfg.JWTSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error(), err)
		return
	}

	weighnID, err := uuid.Parse(req.PathValue("weighnID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Not a valid UUID", err)
		return
	}
	weighn, err := cfg.db.GetWeighn(req.Context(), weighnID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "Weighn not found", err)
			return
		}
		respondWithError(w, http.StatusInternalServerError,
			"Database error, Weighn retrieval failed", err)
		return
	}

	if weighn.UserID != userID {
		respondWithError(w, http.StatusForbidden, "The user doesn't own this weighn, deletion failed.", err)
		return
	}

	err = cfg.db.DeleteWeighn(req.Context(), weighnID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Deletion failed, Try again.", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
