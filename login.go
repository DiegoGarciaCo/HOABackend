package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/DiegoGarciaCo/homeOwnersApi/internal/auth"
)

func (cfg *apiCfg) login(w http.ResponseWriter, req *http.Request) {
	type reqParams struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	type resParams struct {
		Token        string `json:"token"`
		RefreshToken string `json:"refreshToken"`
	}

	credentials := reqParams{}
	decoder := json.NewDecoder(req.Body)
	err := decoder.Decode(&credentials)
	if err != nil {
		http.Error(w, "Could not decode request", http.StatusInternalServerError)
		return
	}

	user, err := cfg.db.GetUserByUsername(req.Context(), credentials.Username)
	if err != nil {
		http.Error(w, "Incorrect Username or Password", http.StatusBadRequest)
		return
	}

	err = auth.CheckPasswordHash(credentials.Password, user.Password)
	if err != nil {
		http.Error(w, "Incorrect Username or Password", http.StatusUnauthorized)
		return
	}

	token, err := auth.MakeJWT(user.ID, cfg.secret, time.Hour)
	if err != nil {
		http.Error(w, "Could not log in", http.StatusInternalServerError)
		return
	}

	tokens, err := cfg.db.GetAllRefreshTokens(req.Context(), user.ID)
	if err != nil {
		http.Error(w, "Could not log in", http.StatusInternalServerError)
		return
	}

	for _, token := range tokens {
		err = cfg.db.InvalidateRefreshToken(req.Context(), token.Token)
		if err != nil {
			http.Error(w, "Could not log in", http.StatusInternalServerError)
			return
		}
	}

	refreshToken, err := auth.MakeRefreshToken()
	if err != nil {
		http.Error(w, "Could not log in", http.StatusInternalServerError)
		return
	}

	respondWithJSON(w, http.StatusOK, resParams{
		Token:        token,
		RefreshToken: refreshToken,
	})
}
