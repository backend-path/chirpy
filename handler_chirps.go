package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/backend-path/chirpy/helper"
	"github.com/backend-path/chirpy/internal/auth"
	"github.com/backend-path/chirpy/internal/database"
	"github.com/google/uuid"
)

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UserID    uuid.UUID `json:"user_id"`
	Body      string    `json:"body"`
}

func (cfg *apiConfig) handlerChirps(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		helper.RespondWithError(w, http.StatusUnauthorized, "Couldn't find JWT")
		return
	}
	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		helper.RespondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT")
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		helper.RespondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}

	cleaned, err := validateChirps(params.Body)
	if err != nil {
		helper.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	chirp, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   cleaned,
		UserID: userID,
	})

	helper.RespondWithJSON(w, http.StatusCreated, Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	})
}

func validateChirps(body string) (string, error) {
	const maxChirpLength = 140
	if utf8.RuneCountInString(body) > maxChirpLength {
		return "", errors.New("Chirp is too long")
	}

	badWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}
	cleaned := getCleanedBody(body, badWords)
	return cleaned, nil
}

func getCleanedBody(body string, badWords map[string]struct{}) string {
	words := strings.Split(body, " ")
	for i, word := range words {

		if _, ok := badWords[strings.ToLower(word)]; ok {
			words[i] = "****"
		}
	}
	return strings.Join(words, " ")
}

func (cfg *apiConfig) handlerGetChirpy(w http.ResponseWriter, r *http.Request) {
	sortOrder := r.URL.Query().Get("sort")
	if sortOrder == "" {
		sortOrder = "asc"
	}
	if sortOrder != "asc" && sortOrder != "desc" {
		helper.RespondWithError(w, http.StatusBadRequest, "sort must be asc or desc")
		return
	}

	var chirps []database.Chirp
	var err error

	if authorIDStr := r.URL.Query().Get("author_id"); authorIDStr != "" {
		authorID, parseErr := uuid.Parse(authorIDStr)
		if parseErr != nil {
			helper.RespondWithError(w, http.StatusBadRequest, "invalid author_id")
			return
		}
		chirps, err = cfg.db.GetChirpsByAuthor(r.Context(), authorID)
	} else {
		chirps, err = cfg.db.GetChirps(r.Context())
	}
	if err != nil {
		helper.RespondWithError(w, http.StatusInternalServerError, "couldn't get chirps")
		return
	}

	sort.Slice(chirps, func(i, j int) bool {
		if sortOrder == "desc" {
			return chirps[i].CreatedAt.After(chirps[j].CreatedAt)
		}
		return chirps[i].CreatedAt.Before(chirps[j].CreatedAt)
	})

	datas := make([]Chirp, 0, len(chirps))

	for _, chirp := range chirps {
		datas = append(datas, Chirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		})

	}

	dat, err := json.Marshal(datas)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(dat)
}

func (cfg *apiConfig) handlerChirpyById(w http.ResponseWriter, r *http.Request) {
	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		helper.RespondWithError(w, http.StatusBadRequest, "invalid chirp ID")
		return
	}

	chirpyData, err := cfg.db.GetChirpy(r.Context(), chirpID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			helper.RespondWithError(w, http.StatusNotFound, "chirp not found")
			return
		}
		helper.RespondWithError(w, http.StatusInternalServerError, "couldn't get chirp")
		return
	}

	helper.RespondWithJSON(w, http.StatusOK, Chirp{
		ID:        chirpyData.ID,
		CreatedAt: chirpyData.CreatedAt,
		UpdatedAt: chirpyData.UpdatedAt,
		Body:      chirpyData.Body,
		UserID:    chirpyData.UserID,
	})

}

func (cfg *apiConfig) handlerDeleteChirp(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		helper.RespondWithError(w, http.StatusUnauthorized, "Couldn't find JWT")
		return
	}
	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		helper.RespondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT")
		return
	}

	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		helper.RespondWithError(w, http.StatusNotFound, "chirp not found")
		return
	}

	chirp, err := cfg.db.GetChirpy(r.Context(), chirpID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			helper.RespondWithError(w, http.StatusNotFound, "chirp not found")
			return
		}
		helper.RespondWithError(w, http.StatusInternalServerError, "couldn't get chirp")
		return
	}

	if chirp.UserID != userID {
		helper.RespondWithError(w, http.StatusForbidden, "You can't delete this chirp")
		return
	}

	if err := cfg.db.DeleteChirp(r.Context(), chirpID); err != nil {
		helper.RespondWithError(w, http.StatusInternalServerError, "couldn't delete chirp")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
