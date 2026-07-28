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

func (cfg *apiConfig) handlerUserUpgradedWebhook(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	type userUpgradedParams struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		utils.RespondWithError(w, 401, "unauthorized")
		return
	}

	if apiKey == "" || apiKey != cfg.polkaKey {
		utils.RespondWithError(w, 401, "unauthorized")
		return
	}

	var params userUpgradedParams
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&params); err != nil {
		utils.RespondWithError(w, 400, "body missing")
		return
	}

	if params.Event != "user.upgraded" {
		utils.RespondWithJSON(w, 204, nil)
		return
	}

	userID, err := uuid.Parse(params.Data.UserID)
	if err != nil {
		utils.RespondWithError(w, 400, "wrong user_id")
		return
	}

	res, err := cfg.dbQueries.UpdateChirpyRed(r.Context(), db.UpdateChirpyRedParams{
		IsChirpyRed: sql.NullBool{Bool: true, Valid: true},
		UpdatedAt:   time.Now(),
		ID:          userID,
	})
	if err != nil {
		utils.RespondWithError(w, 400, "user not found")
		return
	}

	utils.RespondWithJSON(w, 204, db.UpdateChirpyRedRow{
		ID:          res.ID,
		CreatedAt:   res.CreatedAt,
		UpdatedAt:   res.UpdatedAt,
		Email:       res.Email,
		IsChirpyRed: res.IsChirpyRed,
	})
}
