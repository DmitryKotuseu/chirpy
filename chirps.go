package main

import (
	"encoding/json"
	"log"
	"net/http"
	"unicode/utf8"
)

const maxChirpLength = 140

func handleValidateChirp(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Body string `json:"body"`
	}
	type response struct {
		Valid bool `json:"valid"`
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

	respondWithJSON(w, http.StatusOK, response{Valid: true})
}
