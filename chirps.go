package main

import (
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"
)

const maxChirpLength = 140

var profaneWords = []string{"kerfuffle", "sharbert", "fornax"}

func handleValidateChirp(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Body string `json:"body"`
	}
	type response struct {
		CleanedBody string `json:"cleaned_body"`
	}

	params := request{}
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusBadRequest, "Failed to decode parameters")
		return
	}

	if utf8.RuneCountInString(params.Body) > maxChirpLength {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	respondWithJSON(w, http.StatusOK, response{CleanedBody: censorProfanity(params.Body)})
}

func censorProfanity(text string) string {
	words := strings.Split(text, " ")
	for i, word := range words {
		if slices.Contains(profaneWords, strings.ToLower(word)) {
			words[i] = "****"
		}
	}
	return strings.Join(words, " ")
}
