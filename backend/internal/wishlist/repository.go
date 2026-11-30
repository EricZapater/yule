package wishlist

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetUserWishlist(editionID, userID string) ([]WishlistItem, error) {
	query := `
		SELECT id, edition_id, user_id, title, price_estimated, url, image_url, notes, created_at
		FROM wishlist_items
		WHERE edition_id = $1 AND user_id = $2
		ORDER BY created_at ASC
	`
	rows, err := r.db.Query(query, editionID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []WishlistItem
	for rows.Next() {
		var it WishlistItem
		if err := rows.Scan(&it.ID, &it.EditionID, &it.UserID, &it.Title, &it.PriceEstimated, &it.URL, &it.ImageURL, &it.Notes, &it.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, nil
}

func (r *Repository) CreateItem(editionID, userID string, req CreateWishlistItemRequest) (*WishlistItem, error) {
	id := uuid.New().String()
	query := `
		INSERT INTO wishlist_items (id, edition_id, user_id, title, price_estimated, url, image_url, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, edition_id, user_id, title, price_estimated, url, image_url, notes, created_at
	`
	var it WishlistItem
	err := r.db.QueryRow(query, id, editionID, userID, req.Title, req.PriceEstimated, req.URL, req.ImageURL, req.Notes).
		Scan(&it.ID, &it.EditionID, &it.UserID, &it.Title, &it.PriceEstimated, &it.URL, &it.ImageURL, &it.Notes, &it.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &it, nil
}

func (r *Repository) UpdateItem(itemID, userID string, req CreateWishlistItemRequest) (*WishlistItem, error) {
	query := `
		UPDATE wishlist_items
		SET title = $1, price_estimated = $2, url = $3, image_url = $4, notes = $5
		WHERE id = $6 AND user_id = $7
		RETURNING id, edition_id, user_id, title, price_estimated, url, image_url, notes, created_at
	`
	var it WishlistItem
	err := r.db.QueryRow(query, req.Title, req.PriceEstimated, req.URL, req.ImageURL, req.Notes, itemID, userID).
		Scan(&it.ID, &it.EditionID, &it.UserID, &it.Title, &it.PriceEstimated, &it.URL, &it.ImageURL, &it.Notes, &it.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &it, nil
}

func (r *Repository) DeleteItem(itemID, userID string) error {
	query := `DELETE FROM wishlist_items WHERE id = $1 AND user_id = $2`
	_, err := r.db.Exec(query, itemID, userID)
	return err
}

// CopyPreviousWishlist copia els desitjos que l'usuari tenia en un sorteig/edició anterior cap a l'edició actual.
func (r *Repository) CopyPreviousWishlist(currentEditionID, userID string) (int, error) {
	// Trobar l'edició anterior on l'usuari tenia desitjos
	queryPrev := `
		SELECT edition_id 
		FROM wishlist_items 
		WHERE user_id = $1 AND edition_id <> $2 
		ORDER BY created_at DESC 
		LIMIT 1
	`
	var prevEditionID string
	err := r.db.QueryRow(queryPrev, userID, currentEditionID).Scan(&prevEditionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil // No hi ha cap edició anterior amb desitjos
		}
		return 0, err
	}

	// Copiar els desitjos de l'edició anterior que no estiguin ja a l'edició actual (per títol)
	queryCopy := `
		INSERT INTO wishlist_items (id, edition_id, user_id, title, price_estimated, url, image_url, notes)
		SELECT gen_random_uuid(), $1, user_id, title, price_estimated, url, image_url, notes
		FROM wishlist_items
		WHERE edition_id = $2 AND user_id = $3
		  AND title NOT IN (SELECT title FROM wishlist_items WHERE edition_id = $1 AND user_id = $3)
	`
	res, err := r.db.Exec(queryCopy, currentEditionID, prevEditionID, userID)
	if err != nil {
		return 0, err
	}
	count, _ := res.RowsAffected()
	return int(count), nil
}

func (r *Repository) CreateShareLink(userID, token, title string, expiresAt time.Time) (*SharedWishlist, error) {
	id := uuid.New().String()
	query := `
		INSERT INTO shared_wishlists (id, user_id, token, title, expires_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5)
		RETURNING id, user_id, token, title, expires_at, views_count, created_at
	`
	var sw SharedWishlist
	err := r.db.QueryRow(query, id, userID, token, title, expiresAt).
		Scan(&sw.ID, &sw.UserID, &sw.Token, &sw.Title, &sw.ExpiresAt, &sw.ViewsCount, &sw.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &sw, nil
}

func (r *Repository) ListUserShareLinks(userID string) ([]SharedWishlist, error) {
	query := `
		SELECT id, user_id, token, title, expires_at, views_count, created_at
		FROM shared_wishlists
		WHERE user_id = $1::uuid
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []SharedWishlist
	for rows.Next() {
		var sw SharedWishlist
		if err := rows.Scan(&sw.ID, &sw.UserID, &sw.Token, &sw.Title, &sw.ExpiresAt, &sw.ViewsCount, &sw.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, sw)
	}
	return list, nil
}

func (r *Repository) DeleteShareLink(userID, linkID string) error {
	query := `DELETE FROM shared_wishlists WHERE id = $1::uuid AND user_id = $2::uuid`
	_, err := r.db.Exec(query, linkID, userID)
	return err
}

func (r *Repository) GetSharedWishlistByToken(token string) (*SharedWishlist, string, error) {
	query := `
		SELECT sw.id, sw.user_id, sw.token, sw.title, sw.expires_at, sw.views_count, sw.created_at, u.name
		FROM shared_wishlists sw
		JOIN users u ON u.id = sw.user_id
		WHERE sw.token = $1
	`
	var sw SharedWishlist
	var ownerName string
	err := r.db.QueryRow(query, token).
		Scan(&sw.ID, &sw.UserID, &sw.Token, &sw.Title, &sw.ExpiresAt, &sw.ViewsCount, &sw.CreatedAt, &ownerName)
	if err != nil {
		return nil, "", err
	}
	return &sw, ownerName, nil
}

func (r *Repository) IncrementShareLinkViews(token string) error {
	query := `UPDATE shared_wishlists SET views_count = views_count + 1 WHERE token = $1`
	_, err := r.db.Exec(query, token)
	return err
}

func (r *Repository) GetSharedWishlistItems(userID, token string) ([]SharedWishlistItemView, error) {
	query := `
		SELECT w.id, w.edition_id, w.user_id, w.title, w.price_estimated, w.url, w.image_url, w.notes, w.created_at,
		       COALESCE(r.is_reserved, false) as is_reserved,
		       r.reserved_by
		FROM wishlist_items w
		LEFT JOIN shared_wishlist_reservations r ON r.item_id = w.id AND r.token = $2
		WHERE w.user_id = $1::uuid
		  AND w.edition_id = (
		      SELECT edition_id FROM wishlist_items WHERE user_id = $1::uuid ORDER BY created_at DESC LIMIT 1
		  )
		ORDER BY w.created_at ASC
	`
	rows, err := r.db.Query(query, userID, token)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []SharedWishlistItemView
	for rows.Next() {
		var it SharedWishlistItemView
		if err := rows.Scan(
			&it.ID, &it.EditionID, &it.UserID, &it.Title, &it.PriceEstimated, &it.URL, &it.ImageURL, &it.Notes, &it.CreatedAt,
			&it.IsReserved, &it.ReservedBy,
		); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, nil
}

func (r *Repository) ToggleItemReservation(token, itemID, reservedBy string) (bool, error) {
	var exists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM shared_wishlist_reservations WHERE token = $1 AND item_id = $2::uuid)`
	if err := r.db.QueryRow(checkQuery, token, itemID).Scan(&exists); err != nil {
		return false, err
	}

	if exists {
		delQuery := `DELETE FROM shared_wishlist_reservations WHERE token = $1 AND item_id = $2::uuid`
		_, err := r.db.Exec(delQuery, token, itemID)
		return false, err
	}

	id := uuid.New().String()
	name := strings.TrimSpace(reservedBy)
	if name == "" {
		name = "Algú especial"
	}
	insQuery := `
		INSERT INTO shared_wishlist_reservations (id, token, item_id, reserved_by, is_reserved)
		VALUES ($1::uuid, $2, $3::uuid, $4, true)
		ON CONFLICT (token, item_id) DO NOTHING
	`
	_, err := r.db.Exec(insQuery, id, token, itemID, name)
	return true, err
}
