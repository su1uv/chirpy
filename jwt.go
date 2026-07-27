package main

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/su1uv/chirpy/internal/auth"
	"github.com/su1uv/chirpy/internal/db"
	"github.com/su1uv/chirpy/internal/utils"
)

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
