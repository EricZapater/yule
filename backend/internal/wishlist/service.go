package wishlist

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"yule/backend/internal/edition"
	"yule/backend/internal/mailer"

	"github.com/google/uuid"
)

var (
	ErrItemNotFound   = errors.New("article no trobat")
	ErrLinkNotFound   = errors.New("enllaç no trobat o caducat")
	ErrLinkExpired    = errors.New("aquest enllaç màgic ha caducat")
)

type Mailer interface {
	SendSharedWishlistEmail(toEmail, ownerName, listTitle, appURL, shareURL string, items []mailer.EmailWishlistItem) error
	IsConfigured() bool
}

type Service struct {
	repo           *Repository
	editionService *edition.Service
	mailer         Mailer
}

func NewService(repo *Repository, editionService *edition.Service, mailer Mailer) *Service {
	return &Service{
		repo:           repo,
		editionService: editionService,
		mailer:         mailer,
	}
}

func (s *Service) baseURL() string {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("APP_BASE_URL")), "/")
	if baseURL == "" {
		baseURL = "http://localhost:5173"
	}
	return baseURL
}

func (s *Service) GetMyWishlist(userID string) ([]WishlistItem, error) {
	currentEd, err := s.editionService.GetCurrentEdition()
	if err != nil {
		return nil, err
	}
	return s.repo.GetUserWishlist(currentEd.ID, userID)
}

func (s *Service) GetUserWishlist(editionID, userID string) ([]WishlistItem, error) {
	return s.repo.GetUserWishlist(editionID, userID)
}

func (s *Service) AddItem(userID string, req CreateWishlistItemRequest) (*WishlistItem, error) {
	currentEd, err := s.editionService.GetCurrentEdition()
	if err != nil {
		return nil, err
	}
	return s.repo.CreateItem(currentEd.ID, userID, req)
}

func (s *Service) UpdateItem(itemID, userID string, req CreateWishlistItemRequest) (*WishlistItem, error) {
	item, err := s.repo.UpdateItem(itemID, userID, req)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrItemNotFound
	}
	return item, nil
}

func (s *Service) DeleteItem(itemID, userID string) error {
	return s.repo.DeleteItem(itemID, userID)
}

func (s *Service) CopyPreviousWishlist(userID string) (int, error) {
	currentEd, err := s.editionService.GetCurrentEdition()
	if err != nil {
		return 0, err
	}
	return s.repo.CopyPreviousWishlist(currentEd.ID, userID)
}

// CreateShareLink crea un nou enllaç màgic públic amb caducitat.
func (s *Service) CreateShareLink(userID, title string, days int) (*SharedWishlist, error) {
	if days <= 0 {
		days = 7 // 1 setmana per defecte
	}
	cleanTitle := strings.TrimSpace(title)
	if cleanTitle == "" {
		cleanTitle = "La meva llista de desitjos 🎁"
	}

	token := "w_" + uuid.New().String()
	expiresAt := time.Now().Add(time.Duration(days) * 24 * time.Hour)

	sw, err := s.repo.CreateShareLink(userID, token, cleanTitle, expiresAt)
	if err != nil {
		return nil, err
	}
	sw.ShareURL = fmt.Sprintf("%s/compartir/%s", s.baseURL(), sw.Token)
	return sw, nil
}

// ListMyShareLinks retorna els enllaços creats per l'usuari autenticat.
func (s *Service) ListMyShareLinks(userID string) ([]SharedWishlist, error) {
	links, err := s.repo.ListUserShareLinks(userID)
	if err != nil {
		return nil, err
	}
	base := s.baseURL()
	for i := range links {
		links[i].ShareURL = fmt.Sprintf("%s/compartir/%s", base, links[i].Token)
	}
	return links, nil
}

// DeleteShareLink elimina o revoca un enllaç màgic de l'usuari.
func (s *Service) DeleteShareLink(userID, linkID string) error {
	return s.repo.DeleteShareLink(userID, linkID)
}

// GetSharedWishlist obté la llista pública per al token proporcionat si no ha caducat.
func (s *Service) GetSharedWishlist(token string) (*SharedWishlistPublicView, error) {
	sw, ownerName, err := s.repo.GetSharedWishlistByToken(token)
	if err != nil {
		return nil, ErrLinkNotFound
	}

	_ = s.repo.IncrementShareLinkViews(token)

	isExpired := sw.ExpiresAt.Before(time.Now())

	items, err := s.repo.GetSharedWishlistItems(sw.UserID, token)
	if err != nil {
		return nil, err
	}

	return &SharedWishlistPublicView{
		Token:     sw.Token,
		Title:     sw.Title,
		OwnerName: ownerName,
		ExpiresAt: sw.ExpiresAt,
		IsExpired: isExpired,
		Items:     items,
	}, nil
}

// SendSharedWishlistEmail envia els desitjos per correu a qui ho sol·liciti des de la pàgina pública.
func (s *Service) SendSharedWishlistEmail(token, recipientEmail string) error {
	sw, ownerName, err := s.repo.GetSharedWishlistByToken(token)
	if err != nil {
		return ErrLinkNotFound
	}

	if sw.ExpiresAt.Before(time.Now()) {
		return ErrLinkExpired
	}

	itemsView, err := s.repo.GetSharedWishlistItems(sw.UserID, token)
	if err != nil {
		return err
	}

	emailItems := make([]mailer.EmailWishlistItem, len(itemsView))
	for i, it := range itemsView {
		emailItems[i] = mailer.EmailWishlistItem{
			Title:          it.Title,
			PriceEstimated: it.PriceEstimated,
			URL:            it.URL,
			ImageURL:       it.ImageURL,
			Notes:          it.Notes,
		}
	}

	shareURL := fmt.Sprintf("%s/compartir/%s", s.baseURL(), token)
	return s.mailer.SendSharedWishlistEmail(recipientEmail, ownerName, sw.Title, s.baseURL(), shareURL, emailItems)
}

// ToggleItemReservation permet a un visitant de l'enllaç màgic marcar o desmarcar un regal com a pensat/comprat.
func (s *Service) ToggleItemReservation(token, itemID, reservedBy string) (bool, error) {
	sw, _, err := s.repo.GetSharedWishlistByToken(token)
	if err != nil {
		return false, ErrLinkNotFound
	}
	if sw.ExpiresAt.Before(time.Now()) {
		return false, ErrLinkExpired
	}

	return s.repo.ToggleItemReservation(token, itemID, reservedBy)
}

