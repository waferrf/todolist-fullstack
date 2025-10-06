package database

import (
    "database/sql"
    "fmt"
    "log"
    "os"

    "github.com/joho/godotenv"
    _ "github.com/lib/pq"
)

func InitDB() *sql.DB {
    // Charge .env (godotenv de votre go.mod)
    if err := godotenv.Load(); err != nil {
        log.Println("Aucun fichier .env trouvé, utilisation des variables système")
    }

    // Connexion PostgreSQL (lib/pq de votre go.mod)
    connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        os.Getenv("DB_HOST"),
        os.Getenv("DB_PORT"),
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASSWORD"),
        os.Getenv("DB_NAME"),
    )

    db, err := sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal("Erreur d'ouverture de la DB : ", err)
    }

    if err = db.Ping(); err != nil {
        log.Fatal("Erreur de connexion à PostgreSQL : ", err)
    }
    log.Println("✅ Connecté à PostgreSQL !")

    // Création de la table
    createTableSQL := `
        CREATE TABLE IF NOT EXISTS todos (
            id SERIAL PRIMARY KEY,
            title VARCHAR(255) NOT NULL,
            completed BOOLEAN DEFAULT FALSE,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );
    `
    _, err = db.Exec(createTableSQL)
    if err != nil {
        log.Fatal("Erreur création table : ", err)
    }
    log.Println("✅ Table 'todos' prête !")

    return db
}