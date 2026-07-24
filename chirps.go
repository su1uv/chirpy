package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/su1uv/chirpy/internal/db"
	"github.com/su1uv/chirpy/internal/utils"
)

func (cfg *apiConfig) handlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	type reqBody struct {
		Body   string    `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}
	type resBody struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    uuid.UUID `json:"user_id"`
	}

	var req reqBody
	dec := json.NewDecoder(r.Body)
	err := dec.Decode(&req)
	if err != nil {
		utils.RespondWithError(w, 500, "couldn't read the body")
	}

	if len(req.Body) > 140 {
		utils.RespondWithError(w, 400, "Chirp is too long")
		return
	}

	cleanChirp := badWordReplacement(req.Body)
	res, err := cfg.dbQueries.CreateChirp(r.Context(), db.CreateChirpParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Body:      cleanChirp,
		UserID:    req.UserID,
	})
	if err != nil {
		utils.RespondWithError(w, 500, "couldn't create a new chirp")
		return
	}

	utils.RespondWithJSON(w, 201, resBody{
		ID:        res.ID,
		CreatedAt: res.CreatedAt,
		UpdatedAt: res.UpdatedAt,
		Body:      res.Body,
		UserID:    res.UserID,
	})
}

func badWordReplacement(text string) string {
	words := strings.Split(text, " ")
	for i, word := range words {
		word = strings.ToLower(word)
		for _, banWord := range banWords {
			if word == banWord {
				words[i] = "****"
			}
		}
	}

	filteredText := strings.Join(words, " ")

	return filteredText
}
