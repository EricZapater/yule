package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/google/uuid"
)

// AutoMigrate llegeix el fitxer SQL de migració inicial i l'aplica si les taules no existeixen.
func AutoMigrate(conn *sql.DB, migrationFile string) error {
	content, err := os.ReadFile(migrationFile)
	if err != nil {
		log.Printf("⚠️ Avís llegint fitxer de migració %s: %v", migrationFile, err)
	} else {
		if _, err := conn.Exec(string(content)); err != nil {
			log.Printf("⚠️ Avís executant fitxer de migració: %v (continuant amb migracions idempotents)", err)
		}
	}

	// Migració idempotent: eliminar la restricció UNIQUE d'editions.year per permetre crear múltiples sortejos
	_, _ = conn.Exec("ALTER TABLE editions DROP CONSTRAINT IF EXISTS editions_year_key;")

	// Migració idempotent: taules per a llistes de desitjos personals compartides
	sharedWishlistsTables := `
		CREATE TABLE IF NOT EXISTS shared_wishlists (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			token VARCHAR(255) NOT NULL UNIQUE,
			title VARCHAR(255) NOT NULL DEFAULT 'Llista de desitjos',
			expires_at TIMESTAMPTZ NOT NULL,
			views_count INT NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE TABLE IF NOT EXISTS shared_wishlist_reservations (
			id UUID PRIMARY KEY,
			token VARCHAR(255) NOT NULL,
			item_id UUID NOT NULL REFERENCES wishlist_items(id) ON DELETE CASCADE,
			reserved_by VARCHAR(255),
			is_reserved BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			CONSTRAINT uq_token_item UNIQUE (token, item_id)
		);

		CREATE INDEX IF NOT EXISTS idx_shared_wishlists_token ON shared_wishlists(token);
		CREATE INDEX IF NOT EXISTS idx_shared_wishlists_user ON shared_wishlists(user_id);
		CREATE INDEX IF NOT EXISTS idx_sw_reservations ON shared_wishlist_reservations(token, item_id);
	`
	if _, err := conn.Exec(sharedWishlistsTables); err != nil {
		log.Printf("❌ Error crític creant taules de shared_wishlists: %v", err)
		return fmt.Errorf("error creant taules shared_wishlists: %w", err)
	}

	return nil
}

// SeedInitialData assegura l'edició activa i configura l'administrador si està definit a l'entorn.
func SeedInitialData(conn *sql.DB) error {
	// 1. Assegurar edició actual 2026
	seedEdition := `
		INSERT INTO editions (id, year, name, budget_limit, status) VALUES
		('e0000000-0000-0000-0000-000000002026', 2026, 'Nadal 2026', 30.00, 'wishlists_open')
		ON CONFLICT (id) DO NOTHING;
	`
	if _, err := conn.Exec(seedEdition); err != nil {
		return err
	}

	adminEmail := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
	if adminEmail == "" {
		log.Println("ℹ️ Cap ADMIN_EMAIL configurat a .env.backend. El primer usuari que accedeixi serà administrador automàticament.")
		return nil
	}

	adminName := strings.TrimSpace(os.Getenv("ADMIN_NAME"))
	if adminName == "" {
		adminName = "Administrador"
	}

	log.Printf("👑 Sincronitzant usuari administrador (%s <%s>)...", adminName, adminEmail)

	// 2. Inserir o actualitzar l'Administrador definit a l'entorn
	newID := uuid.New().String()
	var adminUserID string
	err := conn.QueryRow(`
		INSERT INTO users (id, name, email, role) VALUES ($1, $2, $3, 'admin')
		ON CONFLICT (email) DO UPDATE SET role = 'admin', name = EXCLUDED.name
		RETURNING id
	`, newID, adminName, adminEmail).Scan(&adminUserID)
	if err != nil {
		log.Printf("⚠️ Error sincronitzant admin a la BD: %v", err)
		return err
	}

	// 3. Vincular l'Administrador a l'edició activa
	_, err = conn.Exec(`
		INSERT INTO edition_members (edition_id, user_id, is_active)
		VALUES ('e0000000-0000-0000-0000-000000002026', $1, true)
		ON CONFLICT DO NOTHING
	`, adminUserID)
	if err != nil {
		log.Printf("⚠️ Error vinculant admin a l'edició: %v", err)
		return err
	}

	log.Printf("✅ Administrador (%s <%s>) preparat amb èxit!", adminName, adminEmail)
	return nil
}
