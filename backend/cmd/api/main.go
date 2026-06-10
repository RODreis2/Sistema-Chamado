package main

import (
	"backend/internal/handlers"
	"backend/internal/repositories"
	"backend/internal/routes"
	"backend/internal/services"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	if err := loadEnvFile(".env"); err != nil {
		log.Printf("arquivo .env nao carregado: %v", err)
	}

	repository, closeRepository, err := buildRepository()
	if err != nil {
		log.Fatalf("erro ao configurar repositorio: %v", err)
	}
	defer closeRepository()

	service := services.NewChamadoService(repository)
	chamadoHandler := handlers.NewChamadoHandler(service)
	r := gin.Default()
	r.Use(corsMiddleware())

	routes.Register(r, chamadoHandler)

	port := getenv("APP_PORT", "8080")
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("erro ao iniciar servidor: %v", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func buildRepository() (repositories.ChamadoRepository, func(), error) {
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		log.Print("DATABASE_URL nao definido; usando repositorio em memoria")
		return repositories.NewInMemoryChamadoRepository(), func() {}, nil
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, func() {}, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, func() {}, err
	}

	migrationsDir := getenv("MIGRATIONS_DIR", "migrations")
	if err := runMigrations(db, migrationsDir); err != nil {
		db.Close()
		return nil, func() {}, err
	}

	log.Print("repositorio PostgreSQL configurado")
	return repositories.NewPostgresChamadoRepository(db), func() { _ = db.Close() }, nil
}

func runMigrations(db *sql.DB, migrationsDir string) error {
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return err
	}

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".sql" {
			continue
		}
		files = append(files, filepath.Join(migrationsDir, entry.Name()))
	}
	sort.Strings(files)

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if _, err := db.Exec(string(content)); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		log.Printf("migration aplicada: %s", file)
	}

	return nil
}

func loadEnvFile(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}

		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}

	return nil
}

func getenv(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	return value
}
