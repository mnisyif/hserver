package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/mnisyif/hserver/internal/auth"
	"github.com/mnisyif/hserver/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	platform       string
	secret         string
}

type ReturnChirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

type ReturnUser struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(res, req)
	})
}

func (cfg *apiConfig) metricsHandler(res http.ResponseWriter, req *http.Request) {
	hits := cfg.fileserverHits.Load()
	b := []byte{}

	res.Header().Set("Content-Type", "text/html")
	res.WriteHeader(http.StatusOK)
	res.Write(fmt.Appendf(b,
		`<html>
  <body>
	<h1>Welcome, Chirpy Admin</h1>
	<p>Chirpy has been visited %d times!</p>
  </body>
</html>`, hits))
}

func (cfg *apiConfig) loginHandler(res http.ResponseWriter, req *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	decoder := json.NewDecoder(req.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Could not decode parameters\n")
		return
	}

	user, err := cfg.db.GetUserByEmail(req.Context(), params.Email)
	if err != nil {
		respondWithError(res, http.StatusUnauthorized, "Incorrect email or password\n")
		return
	}

	match, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if err != nil || !match {
		respondWithError(res, http.StatusUnauthorized, "Incorrect email or password\n")
		return
	}

	expireTime := time.Hour

	token, err := auth.MakeJWT(user.ID, cfg.secret, expireTime)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Couldn't create access JWT\n")
		return
	}

	refreshToken := auth.MakeRefreshToken()

	newRefreshTokenParams := database.CreateRefreshTokenParams{
		Token:     refreshToken,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
	}

	newRefreshToken, err := cfg.db.CreateRefreshToken(req.Context(), newRefreshTokenParams)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Could not create a refresh token\n")
		return
	}

	returnUser := ReturnUser{
		ID:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Email:        user.Email,
		Token:        token,
		RefreshToken: newRefreshToken.Token,
	}

	respondWithJSON(res, http.StatusOK, returnUser)

}

func (cfg *apiConfig) NewUserHandler(res http.ResponseWriter, req *http.Request) {

	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(req.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Could not decode parameters\n")
		return
	}

	hashPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Could not hash password\n")
		return
	}

	newUserParams := database.CreateUserParams{
		ID:             uuid.New(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		Email:          params.Email,
		HashedPassword: hashPassword,
	}

	newUser, err := cfg.db.CreateUser(req.Context(), newUserParams)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Could not create a user\n")
		return
	}

	returnNewUser := ReturnUser{
		ID:        newUser.ID,
		CreatedAt: newUser.CreatedAt,
		UpdatedAt: newUser.UpdatedAt,
		Email:     newUser.Email,
	}

	respondWithJSON(res, http.StatusCreated, returnNewUser)
}

func (cfg *apiConfig) resetHandler(res http.ResponseWriter, req *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(res, http.StatusForbidden, "You do not have clearance here, shoo away\n")
		return
	}

	err := cfg.db.ResetTable(req.Context())
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Could not truncate table\n")
		return
	}

	_ = cfg.fileserverHits.Swap(0)
	respondWithJSON(res, http.StatusOK, struct{}{})
}

func healthHandler(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
	res.WriteHeader(http.StatusOK)
	res.Write([]byte(`OK`))
}

func respondWithError(res http.ResponseWriter, code int, msg string) {
	if code > 499 {
		log.Printf("Responding with 5XX error: %s", msg)
	}

	type errorResponse struct {
		Error string `json:"error"`
	}

	respondWithJSON(res, code, errorResponse{
		Error: msg,
	})
}

func respondWithJSON(res http.ResponseWriter, code int, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		res.WriteHeader(500)
		return
	}

	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(code)
	res.Write(data)
}

func (cfg *apiConfig) getChirpsHandler(res http.ResponseWriter, req *http.Request) {

	returnChirps := []ReturnChirp{}
	getChirps, err := cfg.db.GetChirps(req.Context())
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Could not get chirps\n")
		return
	}

	for _, chirp := range getChirps {
		returnChirp := ReturnChirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		}
		returnChirps = append(returnChirps, returnChirp)
	}

	respondWithJSON(res, http.StatusOK, returnChirps)
}

func (cfg *apiConfig) newChirpHandler(res http.ResponseWriter, req *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	tokenString, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(res, http.StatusUnauthorized, "Could not get authorization token\n")
		return
	}

	userID, err := auth.ValidateJWT(tokenString, cfg.secret)
	if err != nil {
		respondWithError(res, http.StatusUnauthorized, "Couldnt validate token\n")
		return
	}

	decoder := json.NewDecoder(req.Body)
	params := parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(res, http.StatusBadRequest, "Could not decode parameters\n")
		return
	}

	// error checking
	// if message is longer than 140 characters
	const validChirpLength = 140
	if len(params.Body) > validChirpLength {
		respondWithError(res, http.StatusBadRequest, "Chirp is too long\n")
		return
	}

	// if message has profane words
	badWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}

	chirpWords := strings.Split(params.Body, " ")

	for i, word := range chirpWords {
		lowered := strings.ToLower(word)
		if _, ok := badWords[lowered]; ok {
			chirpWords[i] = "****"
		}
	}

	cleanChirp := strings.Join(chirpWords, " ")

	newChirpParams := database.CreateChirpParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Body:      cleanChirp,
		UserID:    userID,
	}

	newChirp, err := cfg.db.CreateChirp(req.Context(), newChirpParams)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Could not create new chirp\n")
		return
	}

	returnNewChirp := ReturnChirp{
		ID:        newChirp.ID,
		CreatedAt: newChirp.CreatedAt,
		UpdatedAt: newChirp.UpdatedAt,
		Body:      newChirp.Body,
		UserID:    newChirp.UserID,
	}

	// incase all is well
	respondWithJSON(res, http.StatusCreated, returnNewChirp)
}

func (cfg *apiConfig) getChirpByIDHandler(res http.ResponseWriter, req *http.Request) {
	strChirpID := req.PathValue("chirpID")
	chirpID, err := uuid.Parse(strChirpID)
	if err != nil {
		respondWithError(res, http.StatusBadRequest, "Could not read chirp ID\n")
		return
	}

	chirp, err := cfg.db.GetChirpByID(req.Context(), chirpID)
	if err != nil {
		respondWithError(res, http.StatusNotFound, "Could not fetch chirp by id\n")
		return
	}

	returnChirp := ReturnChirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}

	respondWithJSON(res, http.StatusOK, returnChirp)
}

func (cfg *apiConfig) refreshTokenHandler(res http.ResponseWriter, req *http.Request) {
	type ReturnToken struct {
		Token string `json:"token"`
	}

	tokenHeader, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(res, http.StatusUnauthorized, "Could not read token\n")
		return
	}

	refreshToken, err := cfg.db.GetRefreshToken(req.Context(), tokenHeader)
	if err != nil {
		respondWithError(res, http.StatusUnauthorized, "401 Unauthorized\n")
		return
	}

	if refreshToken.ExpiresAt.Before(time.Now()) || refreshToken.RevokedAt.Valid {
		respondWithError(res, http.StatusUnauthorized, "Invalid or expired refresh token\n")
		return
	}

	accessToken, err := auth.MakeJWT(refreshToken.UserID, cfg.secret, time.Hour)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Could not issue a new token\n")
		return
	}

	returnToken := ReturnToken{
		Token: accessToken,
	}
	respondWithJSON(res, http.StatusOK, returnToken)
}

func (cfg *apiConfig) revokeTokenHandler(res http.ResponseWriter, req *http.Request) {
	refrehTokenHeader, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(res, http.StatusUnauthorized, "Could not read token\n")
		return
	}

	err = cfg.db.RevokeRefreshToken(req.Context(), refrehTokenHeader)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Could not revoke refresh token\n")
		return
	}

	res.WriteHeader(http.StatusNoContent)
}
