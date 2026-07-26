package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/su1uv/chirpy/internal/auth"
	"github.com/su1uv/chirpy/internal/db"
	"github.com/su1uv/chirpy/internal/utils"
)

type userParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type user struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func (cfg *apiConfig) handlerLoginUser(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var req userParams
	dec := json.NewDecoder(r.Body)
	err := dec.Decode(&req)
	if err != nil {
		utils.RespondWithError(w, 500, "couldn't read the req body")
		return
	}

	userForAuth, err := cfg.dbQueries.GetUserForAuth(r.Context(), req.Email)
	if err != nil {
		utils.RespondWithError(w, 400, "user not found")
		return
	}

	match, err := auth.CheckPasswordHash(req.Password, userForAuth.HashedPassword)
	if err != nil {
		utils.RespondWithError(w, 500, "error checking credentials")
		return
	}

	if !match {
		utils.RespondWithError(w, 401, "wrong credentials")
		return
	}

	utils.RespondWithJSON(w, 200, user{
		ID:        userForAuth.ID,
		CreatedAt: userForAuth.CreatedAt,
		UpdatedAt: userForAuth.UpdatedAt,
		Email:     userForAuth.Email,
	})
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req userParams
	dec := json.NewDecoder(r.Body)
	err := dec.Decode(&req)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "couldn't read request")
		return
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		utils.RespondWithError(w, 500, "couldn't save password")
		return
	}

	res, err := cfg.dbQueries.CreateUser(r.Context(), db.CreateUserParams{
		ID:             uuid.New(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		Email:          req.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "couldn't create a user")
	}

	utils.RespondWithJSON(w, http.StatusCreated, user{
		ID:        res.ID,
		CreatedAt: res.CreatedAt,
		UpdatedAt: res.UpdatedAt,
		Email:     res.Email,
	})
}
