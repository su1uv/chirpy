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
	Email            string `json:"email"`
	Password         string `json:"password"`
	ExpiresInSeconds int    `json:"expires_in_seconds,omitempty"`
}

type user struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
}

type updatedUser struct {
	ID          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Email       string    `json:"email"`
	IsChirpyRed bool      `json:"is_chirpy_read"`
}

func (cfg *apiConfig) handlerUpdateUser(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	type updateUserParams struct {
		Email    string `json:"email"`
		Password string `json:"password"`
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

	var params updateUserParams
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&params); err != nil {
		utils.RespondWithError(w, 400, "couldn't decode req body")
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		utils.RespondWithError(w, 500, "could't hash password")
		return
	}

	res, err := cfg.dbQueries.UpdateUser(r.Context(), db.UpdateUserParams{
		Email:          params.Email,
		HashedPassword: hashedPassword,
		UpdatedAt:      time.Now(),
		ID:             userID,
	})
	if err != nil {
		utils.RespondWithError(w, 500, "couldn't update user")
		return
	}

	isChirpyRed := false
	if res.IsChirpyRed.Valid {
		isChirpyRed = res.IsChirpyRed.Bool
	}

	utils.RespondWithJSON(w, 200, updatedUser{
		ID:          res.ID,
		CreatedAt:   res.CreatedAt,
		UpdatedAt:   res.UpdatedAt,
		Email:       res.Email,
		IsChirpyRed: isChirpyRed,
	})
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

	expiresIn := time.Hour
	if req.ExpiresInSeconds != 0 && time.Duration(req.ExpiresInSeconds)*time.Second < time.Hour {
		expiresIn = time.Duration(req.ExpiresInSeconds) * time.Second
	}

	token, err := auth.MakeJWT(userForAuth.ID, cfg.tokenSecret, expiresIn)
	if err != nil {
		utils.RespondWithError(w, 500, "error generating jwt token")
		return
	}

	refreshToken := auth.MakeRefreshToken()

	rTokenSaved, err := cfg.dbQueries.CreateRefreshToken(r.Context(), db.CreateRefreshTokenParams{
		Token:     refreshToken,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    userForAuth.ID,
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
	})
	if err != nil {
		utils.RespondWithError(w, 500, "culdn't create refresh token")
		return
	}

	isChirpyRed := false
	if userForAuth.IsChirpyRed.Valid {
		isChirpyRed = userForAuth.IsChirpyRed.Bool
	}

	utils.RespondWithJSON(w, 200, user{
		ID:           userForAuth.ID,
		CreatedAt:    userForAuth.CreatedAt,
		UpdatedAt:    userForAuth.UpdatedAt,
		Email:        userForAuth.Email,
		IsChirpyRed:  isChirpyRed,
		Token:        token,
		RefreshToken: rTokenSaved.Token,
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

	isChirpyRed := false
	if res.IsChirpyRed.Valid {
		isChirpyRed = res.IsChirpyRed.Bool
	}

	utils.RespondWithJSON(w, http.StatusCreated, user{
		ID:          res.ID,
		CreatedAt:   res.CreatedAt,
		UpdatedAt:   res.UpdatedAt,
		Email:       res.Email,
		IsChirpyRed: isChirpyRed,
	})
}
