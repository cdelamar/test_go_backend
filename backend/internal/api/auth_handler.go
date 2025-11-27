package api

import (
	"encoding/json"
	"net/http"

	"hypertube/internal/model"
	"hypertube/internal/service/auth"
	"hypertube/internal/store/postgres"

	"golang.org/x/crypto/bcrypt"
)

// AuthHandler regroupe les méthodes liées à l'authentification (Register, Login).
type AuthHandler struct {
	repo postgres.UserRepository
}

// NewAuthHandler crée une nouvelle instance du handler.
// Il a besoin du repository pour pouvoir parler à la base de données.
func NewAuthHandler(repo postgres.UserRepository) *AuthHandler {
	return &AuthHandler{
		repo: repo,
	}
}

// RegisterPayload définit la structure JSON attendue lors de l'inscription.
type RegisterPayload struct {
	Email     string `json:"email"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// Register gère la requête HTTP POST /auth/register.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	// 1. Décodage du JSON reçu.
	var payload RegisterPayload
	// json.NewDecoder lit le corps de la requête (r.Body) et le transforme en structure Go.
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Format JSON invalide", http.StatusBadRequest)
		return
	}

	// 2. Validation basique (à étoffer plus tard).
	if payload.Email == "" || payload.Password == "" || payload.Username == "" {
		http.Error(w, "Email, Username et Password sont obligatoires", http.StatusBadRequest)
		return
	}

	// 3. Hashage du mot de passe.
	// JAMAIS de mot de passe en clair en base de données !
	// bcrypt génère un "salt" automatiquement et hash le mot de passe.
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Erreur serveur lors du hashage", http.StatusInternalServerError)
		return
	}

	// 4. Création de l'objet User.
	user := &model.User{
		Email:     payload.Email,
		Username:  payload.Username,
		Password:  string(hashedPassword), // On stocke le hash, pas le mot de passe clair
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
	}

	// 5. Appel au Repository pour sauvegarder en base.
	// r.Context() permet de passer le contexte de la requête HTTP (utile pour l'annulation).
	if err := h.repo.CreateUser(r.Context(), user); err != nil {
		// Note: Ici, on devrait vérifier si l'erreur est "Email déjà pris" pour renvoyer un 409 Conflict.
		// Pour l'instant, on renvoie une erreur générique 500.
		http.Error(w, "Erreur lors de la création de l'utilisateur: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 6. Réponse au client.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201 Created
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Utilisateur créé avec succès",
		"user_id": string(rune(user.ID)), // Juste pour l'exemple, à améliorer
	})
}

// LoginPayload définit la structure JSON attendue pour la connexion.
type LoginPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login gère la requête HTTP POST /auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	// 1. Décodage du JSON
	var payload LoginPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Format JSON invalide", http.StatusBadRequest)
		return
	}

	// 2. Récupération de l'utilisateur par email
	user, err := h.repo.GetUserByEmail(r.Context(), payload.Email)
	if err != nil {
		// On ne dit pas "Email introuvable" pour des raisons de sécurité (user enumeration)
		http.Error(w, "Email ou mot de passe incorrect", http.StatusUnauthorized)
		return
	}

	// 3. Vérification du mot de passe
	// CompareHashAndPassword compare le hash stocké en BDD avec le mot de passe reçu.
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(payload.Password)); err != nil {
		http.Error(w, "Email ou mot de passe incorrect", http.StatusUnauthorized)
		return
	}

	// 4. Génération du Token JWT
	// On utilise notre service de token (à importer)
	// Note: Pour l'instant je mets le code ici, mais il faudra importer le package token
	tokenString, err := auth.GenerateToken(user.ID, user.Email)
	if err != nil {
		http.Error(w, "Erreur lors de la génération du token", http.StatusInternalServerError)
		return
	}

	// 5. Réponse
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"token": tokenString,
		"user":  user.Username,
	})
}
