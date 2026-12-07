package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/backend-path/chirpy/helper"
)

const maxChirpLength = 140

var profaneWords = map[string]struct{}{
	"kerfuffle": {},
	"sharbert":  {},
	"fornax":    {},
}

func handlerValidate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}
	type cleanedResponse struct {
		CleanedBody string `json:"cleaned_body"`
	}

	params := parameters{}
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		helper.RespondWithError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if utf8.RuneCountInString(params.Body) > maxChirpLength {
		helper.RespondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	helper.RespondWithJSON(w, http.StatusOK, cleanedResponse{
		CleanedBody: cleanProfanity(params.Body, profaneWords),
	})
}

func cleanProfanity(body string, badWords map[string]struct{}) string {
	words := strings.Split(body, " ")
	fmt.Println(badWords)
	for i, word := range words {

		if _, ok := badWords[strings.ToLower(word)]; ok {
			words[i] = "****"
		}
	}
	return strings.Join(words, " ")
}
