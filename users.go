package main

import (
	"database/sql"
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
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
}

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		utils.RespondWithError(w, 400, "header missing")
		return
	}

	err = cfg.dbQueries.RevokeRefreshToken(r.Context(), db.RevokeRefreshTokenParams{
		RevokedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt: time.Now(),
		Token:     refreshToken,
	})
	if err != nil {
		utils.RespondWithError(w, 500, "could't revoked token")
		return
	}

	utils.RespondWithJSON(w, 204, "")
}

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	type resBody struct {
		Token string `json:"token"`
	}

	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		utils.RespondWithError(w, 400, "header missing")
		return
	}

	res, err := cfg.dbQueries.GetRefreshToken(r.Context(), refreshToken)
	if err != nil {
		utils.RespondWithError(w, 401, "invalid token")
		return
	}
	if time.Now().After(res.ExpiresAt) {
		utils.RespondWithError(w, 401, "expired token")
		return
	}
	if res.RevokedAt.Valid {
		utils.RespondWithError(w, 401, "token revoked")
		return
	}

	user, err := cfg.dbQueries.GetUserFromRefreshToken(r.Context(), refreshToken)
	if err != nil {
		utils.RespondWithError(w, 500, "couldn't get user")
		return
	}

	accessToken, err := auth.MakeJWT(user.ID, cfg.tokenSecret, time.Hour)
	if err != nil {
		utils.RespondWithError(w, 500, "couldn't create access token")
		return
	}

	utils.RespondWithJSON(w, 200, resBody{
		Token: accessToken,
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

	utils.RespondWithJSON(w, 200, user{
		ID:           userForAuth.ID,
		CreatedAt:    userForAuth.CreatedAt,
		UpdatedAt:    userForAuth.UpdatedAt,
		Email:        userForAuth.Email,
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

	utils.RespondWithJSON(w, http.StatusCreated, user{
		ID:        res.ID,
		CreatedAt: res.CreatedAt,
		UpdatedAt: res.UpdatedAt,
		Email:     res.Email,
	})
}
