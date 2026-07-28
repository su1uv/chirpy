package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/su1uv/chirpy/internal/auth"
	"github.com/su1uv/chirpy/internal/db"
	"github.com/su1uv/chirpy/internal/utils"
)

type chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func (cfg *apiConfig) handlerDeleteChirp(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		utils.RespondWithError(w, 400, "chirpID missing")
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		utils.RespondWithError(w, 401, "missing auth header")
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.tokenSecret)
	if err != nil {
		utils.RespondWithError(w, 401, "invalid token")
		return
	}

	chirp, err := cfg.dbQueries.GetChirpByID(r.Context(), chirpID)
	if err != nil {
		utils.RespondWithError(w, 404, "chirp not found")
		return
	}

	if chirp.UserID != userID {
		utils.RespondWithError(w, 403, "unauthorized")
		return
	}

	if err = cfg.dbQueries.DeleteChirp(r.Context(), db.DeleteChirpParams{
		ID:     chirpID,
		UserID: userID,
	}); err != nil {
		utils.RespondWithError(w, 500, "couldn't delete chirp")
		return
	}

	utils.RespondWithJSON(w, 204, nil)
}

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		utils.RespondWithError(w, 500, "couldn't get chirp_id")
		return
	}

	res, err := cfg.dbQueries.GetChirpByID(r.Context(), chirpID)
	if err != nil {
		utils.RespondWithError(w, 404, "couldn't get chirp")
		return
	}

	utils.RespondWithJSON(w, 200, chirp{
		ID:        res.ID,
		CreatedAt: res.CreatedAt,
		UpdatedAt: res.UpdatedAt,
		Body:      res.Body,
		UserID:    res.UserID,
	})
}

func sortFromRequest(r *http.Request) string {
	sortBy := r.URL.Query().Get("sort")
	if sortBy == "" {
		return "asc"
	}
	if sortBy != "asc" && sortBy != "desc" {
		return "asc"
	}

	return sortBy
}

func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	authorID, err := authorIDFromRequest(r)
	if err != nil {
		utils.RespondWithError(w, 400, "invalid id")
		return
	}

	var dbChirps []db.Chirp
	if authorID == uuid.Nil {
		dbChirps, err = cfg.dbQueries.GetChirps(r.Context())
		if err != nil {
			utils.RespondWithError(w, 500, "couldn't get chirps")
			return
		}
	} else {
		dbChirps, err = cfg.dbQueries.GetChirpsByAuthor(r.Context(), authorID)
		if err != nil {
			utils.RespondWithError(w, 404, "user not found")
			return
		}
	}

	chirps := make([]chirp, len(dbChirps))
	for i, v := range dbChirps {
		chirps[i] = chirp{
			ID:        v.ID,
			CreatedAt: v.CreatedAt,
			UpdatedAt: v.UpdatedAt,
			Body:      v.Body,
			UserID:    v.UserID,
		}
	}

	sortBy := sortFromRequest(r)
	if sortBy == "desc" {
		sort.Slice(chirps, func(i, j int) bool { return chirps[i].CreatedAt.After(chirps[j].CreatedAt) })
	}

	utils.RespondWithJSON(w, 200, chirps)
}

func (cfg *apiConfig) handlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	type reqBody struct {
		Body string `json:"body"`
	}
	token, err := auth.GetBearerToken(r.Header)
	if err != nil || token == "" {
		utils.RespondWithError(w, 401, "unauthorized")
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.tokenSecret)
	if err != nil {
		utils.RespondWithError(w, 401, "unauthorized")
		return
	}

	var req reqBody
	dec := json.NewDecoder(r.Body)
	err = dec.Decode(&req)
	if err != nil {
		utils.RespondWithError(w, 500, "couldn't read the body")
		return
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
		UserID:    userID,
	})
	if err != nil {
		utils.RespondWithError(w, 400, "couldn't create a new chirp")
		fmt.Printf("ERROR: %s", err.Error())
		return
	}

	utils.RespondWithJSON(w, 201, chirp{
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

func authorIDFromRequest(r *http.Request) (uuid.UUID, error) {
	authorIDString := r.URL.Query().Get("author_id")
	if authorIDString == "" {
		return uuid.Nil, nil
	}
	authorID, err := uuid.Parse(authorIDString)
	if err != nil {
		return uuid.Nil, err
	}

	return authorID, nil
}
