package main

import (
	"encoding/json"
	"net/http"

	"github.com/DiegoGarciaCo/homeOwnersApi/internal/auth"
)

func (cfg *apiCfg) validateJwt(w http.ResponseWriter, req *http.Request) {
	type reqParams struct {
		Token string `json:"token"`
	}

	var reqBody reqParams
	decoder := json.NewDecoder(req.Body)
	err := decoder.Decode(&reqBody)
	if err != nil {
		http.Error(w, "Could not decode request", http.StatusInternalServerError)
		return
	}

	if reqBody.Token == "" {
		http.Error(w, "Invalid token", http.StatusBadRequest)
		return
	}

	_, err = auth.ValidateJWT(reqBody.Token, cfg.secret)
	if err != nil {
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	type resParams struct {
		IsValid bool `json:"isValid"`
	}

	respondWithJSON(w, http.StatusOK, resParams{IsValid: true})
}
