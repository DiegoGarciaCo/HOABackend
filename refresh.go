package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/DiegoGarciaCo/homeOwnersApi/internal/auth"
)

func (cfg *apiCfg) refresh(w http.ResponseWriter, req *http.Request) {
	type reqParams struct {
		RefreshToken string `json:"refreshToken"`
	}

	var reqBody reqParams
	decoder := json.NewDecoder(req.Body)
	err := decoder.Decode(&reqBody)
	if err != nil {
		http.Error(w, "Could not decode request", http.StatusInternalServerError)
		return
	}

	if reqBody.RefreshToken == "" {
		http.Error(w, "Refresh token is required", http.StatusBadRequest)
		return
	}

	refreshToken, err := cfg.db.GetRefreshToken(req.Context(), reqBody.RefreshToken)
	if err != nil {
		http.Error(w, "Could not get refresh token", http.StatusInternalServerError)
		return
	}

	if refreshToken.ExpiresAt.Before(time.Now()) {
		http.Error(w, "Refresh token has expired", http.StatusBadRequest)
		return
	}

	if refreshToken.RevokedAt.Valid {
		http.Error(w, "Refresh token has been revoked", http.StatusBadRequest)
		return
	}

	token, err := auth.MakeJWT(refreshToken.UserID, cfg.secret, time.Hour)
	if err != nil {
		http.Error(w, "Could not make JWT", http.StatusInternalServerError)
		return
	}

	type resBody struct {
		Token string `json:"token"`
	}
	respondWithJSON(w, http.StatusOK, resBody{Token: token})

}
