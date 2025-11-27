package postgres

import (
	"context"
	"fmt"
	"time"

	"hypertube/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

// UserRepository définit les méthodes disponibles pour interagir avec les utilisateurs en base de données.
// C'est une bonne pratique de définir une interface pour faciliter les tests (mocking).
type UserRepository interface {
	CreateUser(ctx context.Context, user *model.User) error
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
}

// dbRepository est l'implémentation concrète de notre interface UserRepository.
// Elle contient un pointeur vers le pool de connexion à la base de données.
type dbRepository struct {
	db *pgxpool.Pool
}

// NewUserRepository crée une nouvelle instance de notre repository.
// Elle prend en paramètre la connexion à la base de données.
func NewUserRepository(db *pgxpool.Pool) UserRepository {
	return &dbRepository{
		db: db,
	}
}

// CreateUser insère un nouvel utilisateur dans la base de données.
// ctx (Context) : Permet de gérer les timeouts et l'annulation de la requête.
// user : Pointeur vers la structure User contenant les données à insérer.
func (r *dbRepository) CreateUser(ctx context.Context, user *model.User) error {
	// 1. Définition de la requête SQL.
	// On utilise des placeholders ($1, $2, ...) pour éviter les injections SQL.
	// C'est PostgreSQL qui se chargera de remplacer ces valeurs de manière sécurisée.
	query := `
		INSERT INTO users (email, username, password, first_name, last_name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	// 2. Préparation des données temporelles.
	now := time.Now()

	// 3. Exécution de la requête.
	// QueryRow est utilisé car on attend une seule ligne en retour (l'ID généré grâce au RETURNING id).
	// Scan permet de copier la valeur retournée par la base de données dans notre variable user.ID.
	err := r.db.QueryRow(ctx, query,
		user.Email,
		user.Username,
		user.Password, // Attention : Ce mot de passe doit déjà être hashé avant d'arriver ici !
		user.FirstName,
		user.LastName,
		now,
		now,
	).Scan(&user.ID)

	// 4. Gestion des erreurs.
	if err != nil {
		return fmt.Errorf("impossible de créer l'utilisateur : %w", err)
	}

	// Si tout s'est bien passé, user.ID contient maintenant l'ID généré par la base de données.
	return nil
}

// GetUserByEmail récupère un utilisateur par son email.
// Utile pour vérifier si un email existe déjà lors de l'inscription ou pour le login.
func (r *dbRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `
		SELECT id, email, username, password, first_name, last_name, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	var user model.User
	// QueryRow exécute la requête et attend une ligne.
	// Scan mappe les colonnes retournées vers les champs de notre structure.
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.Password,
		&user.FirstName,
		&user.LastName,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
