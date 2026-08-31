package main

import (
	"fmt"
	"net/http"

	"github.com/moawedmohamed/rssagg/internal/auth"
	"github.com/moawedmohamed/rssagg/internal/database"
)

type authHandler func(http.ResponseWriter, *http.Request, database.User)

func (apiCfg *apiConfig) middlewareAuth(handler authHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apikey, err := auth.GetApiKey(r.Header)
		if err != nil {
			responseWithError(w, 403, fmt.Sprintf("Auth error %v:", err))
			return
		}

		user, err := apiCfg.DB.GetUserByAPIKey(r.Context(), apikey)
		if err != nil {
			responseWithError(w, 404, fmt.Sprintf("Couldn't get user%v:", err))
			return
		}

		handler(w, r, user)
	}
}
