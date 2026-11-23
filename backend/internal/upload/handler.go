package upload

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"yule/backend/internal/shared"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	uploadDir string
}

func NewHandler(uploadDir string) *Handler {
	_ = os.MkdirAll(uploadDir, 0755)
	return &Handler{uploadDir: uploadDir}
}

func (h *Handler) UploadPhoto(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		shared.RespondError(c, http.StatusBadRequest, "BAD_REQUEST", "Cal adjuntar un fitxer d'imatge")
		return
	}

	// Obrir el fitxer per comprovar el tipus real (magic bytes)
	src, err := file.Open()
	if err != nil {
		shared.RespondError(c, http.StatusBadRequest, "BAD_REQUEST", "No s'ha pogut llegir el fitxer adjunt")
		return
	}
	defer src.Close()

	// Llegir els primers 512 bytes per detectar el MIME type real
	buf := make([]byte, 512)
	n, _ := src.Read(buf)
	contentType := http.DetectContentType(buf[:n])

	ext := strings.ToLower(filepath.Ext(file.Filename))
	var targetExt string

	switch {
	case strings.HasPrefix(contentType, "image/jpeg"):
		targetExt = ".jpg"
	case strings.HasPrefix(contentType, "image/png"):
		targetExt = ".png"
	case strings.HasPrefix(contentType, "image/webp"):
		targetExt = ".webp"
	case strings.HasPrefix(contentType, "image/gif"):
		targetExt = ".gif"
	default:
		// Fallback a comprovació per extensió per a formats no detectats per http.DetectContentType (com HEIC, AVIF, JFIF)
		switch ext {
		case ".jpg", ".jpeg", ".jfif":
			targetExt = ".jpg"
		case ".png":
			targetExt = ".png"
		case ".webp":
			targetExt = ".webp"
		case ".gif":
			targetExt = ".gif"
		case ".heic", ".heif":
			targetExt = ".heic"
		case ".avif":
			targetExt = ".avif"
		default:
			shared.RespondError(c, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("Format d'imatge no permès (%s, admesos: JPG, JPEG, JFIF, PNG, WebP, HEIC, AVIF, GIF)", ext))
			return
		}
	}

	if err := os.MkdirAll(h.uploadDir, 0755); err != nil {
		log.Printf("❌ Error creant directori d'uploads %s: %v", h.uploadDir, err)
	}

	newFileName := fmt.Sprintf("gift-%d-%s%s", time.Now().Unix(), uuid.New().String()[:8], targetExt)
	dst := filepath.Join(h.uploadDir, newFileName)

	if err := c.SaveUploadedFile(file, dst); err != nil {
		log.Printf("❌ Error desant la foto a %s: %v", dst, err)
		shared.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Error desant la foto: "+err.Error())
		return
	}

	photoURL := fmt.Sprintf("/uploads/photos/%s", newFileName)
	c.JSON(http.StatusCreated, gin.H{
		"url": photoURL,
	})
}

