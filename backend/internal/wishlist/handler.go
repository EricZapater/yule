package wishlist

import (
	"errors"
	"fmt"
	"net/http"
	"yule/backend/internal/shared"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetMyWishlist(c *gin.Context) {
	userID, exists := c.Get(shared.ContextUserID)
	if !exists {
		shared.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sessió requerida")
		return
	}

	items, err := h.service.GetMyWishlist(userID.(string))
	if err != nil {
		shared.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Error obtenint la llista de desitjos")
		return
	}

	if items == nil {
		items = []WishlistItem{}
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) AddWishlistItem(c *gin.Context) {
	userID, exists := c.Get(shared.ContextUserID)
	if !exists {
		shared.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sessió requerida")
		return
	}

	var req CreateWishlistItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondError(c, http.StatusBadRequest, "BAD_REQUEST", "Cal indicar com a mínim el títol del regal")
		return
	}

	item, err := h.service.AddItem(userID.(string), req)
	if err != nil {
		shared.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Error desant el regal")
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateWishlistItem(c *gin.Context) {
	userID, exists := c.Get(shared.ContextUserID)
	if !exists {
		shared.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sessió requerida")
		return
	}

	itemID := c.Param("item_id")
	if itemID == "" {
		shared.RespondError(c, http.StatusBadRequest, "BAD_REQUEST", "Identificador requerit")
		return
	}

	var req CreateWishlistItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondError(c, http.StatusBadRequest, "BAD_REQUEST", "Dades del regal invàlides")
		return
	}

	item, err := h.service.UpdateItem(itemID, userID.(string), req)
	if err != nil {
		if errors.Is(err, ErrItemNotFound) {
			shared.RespondError(c, http.StatusNotFound, "NOT_FOUND", "Article no trobat")
			return
		}
		shared.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Error actualitzant el regal")
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) DeleteWishlistItem(c *gin.Context) {
	userID, exists := c.Get(shared.ContextUserID)
	if !exists {
		shared.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sessió requerida")
		return
	}

	itemID := c.Param("item_id")
	if itemID == "" {
		shared.RespondError(c, http.StatusBadRequest, "BAD_REQUEST", "Identificador requerit")
		return
	}

	if err := h.service.DeleteItem(itemID, userID.(string)); err != nil {
		shared.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Error eliminant el regal")
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) CopyPreviousWishlist(c *gin.Context) {
	userID, exists := c.Get(shared.ContextUserID)
	if !exists {
		shared.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sessió requerida")
		return
	}

	count, err := h.service.CopyPreviousWishlist(userID.(string))
	if err != nil {
		shared.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Error traspassant desitjos anteriors")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"copied":  count,
		"message": fmt.Sprintf("S'han traspassat %d desitjos de l'edició anterior", count),
	})
}

// CreateShareLink genera un enllaç màgic públic per compartir la llista.
func (h *Handler) CreateShareLink(c *gin.Context) {
	userID, exists := c.Get(shared.ContextUserID)
	if !exists {
		shared.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sessió requerida")
		return
	}

	var req CreateShareLinkRequest
	_ = c.ShouldBindJSON(&req)

	sw, err := h.service.CreateShareLink(userID.(string), req.Title, req.ExpiresDays)
	if err != nil {
		shared.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Error creant l'enllaç de compartir: "+err.Error())
		return
	}

	c.JSON(http.StatusCreated, sw)
}

// ListMyShareLinks retorna els enllaços actius que ha creat l'usuari.
func (h *Handler) ListMyShareLinks(c *gin.Context) {
	userID, exists := c.Get(shared.ContextUserID)
	if !exists {
		shared.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sessió requerida")
		return
	}

	links, err := h.service.ListMyShareLinks(userID.(string))
	if err != nil {
		shared.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Error obtenint els enllaços")
		return
	}

	if links == nil {
		links = []SharedWishlist{}
	}
	c.JSON(http.StatusOK, links)
}

// DeleteShareLink revoca/elimina un enllaç màgic de l'usuari.
func (h *Handler) DeleteShareLink(c *gin.Context) {
	userID, exists := c.Get(shared.ContextUserID)
	if !exists {
		shared.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sessió requerida")
		return
	}

	linkID := c.Param("id")
	if linkID == "" {
		shared.RespondError(c, http.StatusBadRequest, "BAD_REQUEST", "Identificador requerit")
		return
	}

	if err := h.service.DeleteShareLink(userID.(string), linkID); err != nil {
		shared.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Error eliminant l'enllaç")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Enllaç revocat correctament"})
}

// GetSharedWishlist (Públic) retorna la llista per al token proporcionat.
func (h *Handler) GetSharedWishlist(c *gin.Context) {
	token := c.Param("token")
	if token == "" {
		shared.RespondError(c, http.StatusBadRequest, "BAD_REQUEST", "Token requerit")
		return
	}

	view, err := h.service.GetSharedWishlist(token)
	if err != nil {
		if errors.Is(err, ErrLinkNotFound) {
			shared.RespondError(c, http.StatusNotFound, "NOT_FOUND", "Aquest enllaç no existeix o ha estat revocat")
			return
		}
		shared.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Error carregant la llista")
		return
	}

	c.JSON(http.StatusOK, view)
}

// SendSharedWishlistEmail (Públic) envia la llista per correu al visitant que ho demani.
func (h *Handler) SendSharedWishlistEmail(c *gin.Context) {
	token := c.Param("token")
	if token == "" {
		shared.RespondError(c, http.StatusBadRequest, "BAD_REQUEST", "Token requerit")
		return
	}

	var req SendShareEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.RespondError(c, http.StatusBadRequest, "BAD_REQUEST", "Cal indicar un correu vàlid")
		return
	}

	if err := h.service.SendSharedWishlistEmail(token, req.Email); err != nil {
		if errors.Is(err, ErrLinkNotFound) {
			shared.RespondError(c, http.StatusNotFound, "NOT_FOUND", "Aquest enllaç no existeix")
			return
		}
		if errors.Is(err, ErrLinkExpired) {
			shared.RespondError(c, http.StatusGone, "LINK_EXPIRED", "Aquest enllaç màgic ja ha caducat")
			return
		}
		shared.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Error enviant el correu: "+err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "T'hem enviat la llista de desitjos al teu correu! Revisa la teva bústia ✉️",
	})
}

// ReserveSharedItem (Públic) permet reservar o alliberar un article de la llista compartida.
func (h *Handler) ReserveSharedItem(c *gin.Context) {
	token := c.Param("token")
	itemID := c.Param("item_id")
	if token == "" || itemID == "" {
		shared.RespondError(c, http.StatusBadRequest, "BAD_REQUEST", "Paràmetres requerits")
		return
	}

	var req ReserveItemRequest
	_ = c.ShouldBindJSON(&req)

	isReserved, err := h.service.ToggleItemReservation(token, itemID, req.ReservedBy)
	if err != nil {
		if errors.Is(err, ErrLinkNotFound) {
			shared.RespondError(c, http.StatusNotFound, "NOT_FOUND", "Aquest enllaç no existeix")
			return
		}
		if errors.Is(err, ErrLinkExpired) {
			shared.RespondError(c, http.StatusGone, "LINK_EXPIRED", "Aquest enllaç màgic ja ha caducat")
			return
		}
		shared.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Error actualitzant la reserva")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"item_id":     itemID,
		"is_reserved": isReserved,
	})
}

