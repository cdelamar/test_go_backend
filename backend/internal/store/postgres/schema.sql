-- Table utilisateur Client
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255), -- Nullable pour les gens sous OAuth
    first_name VARCHAR(50),
    last_name VARCHAR(50),
    avatar_url TEXT,
    language VARCHAR(5) DEFAULT 'en', -- est-ce qu'on met fr ?
    auth_provider VARCHAR(20) DEFAULT 'local', -- 'local', '42', 'github'
    auth_id VARCHAR(255), -- a revoir ca pas sur d'avoir compris
    reset_token VARCHAR(255),
    reset_token_expiry TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Table des videos
CREATE TABLE IF NOT EXISTS movies (
    id SERIAL PRIMARY KEY,
    imdb_id VARCHAR(20) UNIQUE NOT NULL, -- External ID (e.g., tt1234567)
    title VARCHAR(255) NOT NULL,
    path VARCHAR(512), -- Path vers le fichier video en lcoal (NULL si pas DL)
    status VARCHAR(20) DEFAULT 'pending', -- 'pending', 'downloading', 'ready', 'error'
    last_viewed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, -- clear du cache ( a delete apres 1 mois)
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- table des commentaires
CREATE TABLE IF NOT EXISTS comments (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    movie_id INTEGER REFERENCES movies(id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Table des histrique / video vues
CREATE TABLE IF NOT EXISTS watched_movies (
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    movie_id INTEGER REFERENCES movies(id) ON DELETE CASCADE,
    watched_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, movie_id)
);

-- INDEx pour perfs
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_movies_imdb_id ON movies(imdb_id);
CREATE INDEX IF NOT EXISTS idx_comments_movie_id ON comments(movie_id);
