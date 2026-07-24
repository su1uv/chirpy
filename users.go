package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/su1uv/chirpy/internal/db"
	"github.com/su1uv/chirpy/internal/utils"
)

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	type reqBody struct {
		Email string `json:"email"`
	}
	type resBody struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
	}

	var req reqBody
	dec := json.NewDecoder(r.Body)
	err := dec.Decode(&req)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "couldn't read request")
		return
	}

	res, err := cfg.dbQueries.CreateUser(r.Context(), db.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Email:     req.Email,
	})
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "couldn't create a user")
	}

	utils.RespondWithJSON(w, http.StatusCreated, resBody{
		ID:        res.ID,
		CreatedAt: res.CreatedAt,
		UpdatedAt: res.UpdatedAt,
		Email:     res.Email,
	})
}
