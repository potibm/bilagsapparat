package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/potibm/bilagsapparat/internal/app/domain"
	"github.com/potibm/bilagsapparat/internal/app/einvoice"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

const (
	// MaxUploadBytes limits one uploaded file (phone photos are downscaled in the browser first).
	MaxUploadBytes   = 20 << 20
	uploadDirPerm    = 0o750
	uploadFilePerm   = 0o640
	sniffBytes       = 512
	hashPrefixLength = 2
	contentTypeXML   = "text/xml"
)

var (
	errUploadTooLarge   = errors.New("file is too large")
	errUploadNotAllowed = errors.New("file type not allowed (PDF, JPEG, PNG, WebP, HEIC or XML)")
)

// allowedUploads maps detected (or, for HEIC, declared) content types to the stored file extension.
var allowedUploads = map[string]string{
	"application/pdf": ".pdf",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
	"image/heic":      ".heic",
	contentTypeXML:    ".xml",
	"application/xml": ".xml",
}

// documentStorage keeps uploaded files unchanged, named by their SHA-256, outside every static route.
type documentStorage struct {
	dir string
}

// storedFile is an uploaded file after it has been written.
type storedFile struct {
	FileName    string
	ContentType string
	Size        int64
	SHA256      string
	Path        string
	content     []byte
}

// save validates and writes the upload. The same content is written only once.
func (s documentStorage) save(header *multipart.FileHeader) (*storedFile, error) {
	if header.Size > MaxUploadBytes {
		return nil, errUploadTooLarge
	}

	file, err := header.Open()
	if err != nil {
		return nil, fmt.Errorf("reading upload: %w", err)
	}

	defer func() { _ = file.Close() }()

	content, err := io.ReadAll(io.LimitReader(file, MaxUploadBytes+1))
	if err != nil {
		return nil, fmt.Errorf("reading upload: %w", err)
	}

	if int64(len(content)) > MaxUploadBytes {
		return nil, errUploadTooLarge
	}

	contentType := detectContentType(content, header.Filename)

	extension, allowed := allowedUploads[contentType]
	if !allowed {
		return nil, errUploadNotAllowed
	}

	sum := sha256.Sum256(content)
	hash := hex.EncodeToString(sum[:])
	relative := filepath.Join(hash[:hashPrefixLength], hash+extension)
	target := filepath.Join(s.dir, relative)

	if _, err := os.Stat(target); errors.Is(err, os.ErrNotExist) {
		if err := writeAtomically(target, content); err != nil {
			return nil, err
		}
	}

	return &storedFile{
		FileName:    sanitizeFileName(header.Filename, extension),
		ContentType: contentType,
		Size:        int64(len(content)),
		SHA256:      hash,
		Path:        relative,
		content:     content,
	}, nil
}

func (s documentStorage) open(document *store.Document) (*os.File, error) {
	path := filepath.Join(s.dir, filepath.Clean(document.StoragePath))

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening document %d: %w", document.ID, err)
	}

	return file, nil
}

// detectContentType sniffs the content. HEIC is not known to the sniffer (it reports a generic or MP4 container),
// so for those its extension decides.
func detectContentType(content []byte, fileName string) string {
	head := content[:min(len(content), sniffBytes)]
	detected := strings.SplitN(http.DetectContentType(head), ";", 2)[0] //nolint:mnd // type and parameters

	switch {
	case detected == "text/plain" && bytes.HasPrefix(bytes.TrimSpace(head), []byte("<?xml")):
		return contentTypeXML
	case (detected == "application/octet-stream" || detected == "video/mp4") && isHEIC(fileName):
		return "image/heic"
	default:
		return detected
	}
}

func isHEIC(fileName string) bool {
	extension := strings.ToLower(filepath.Ext(fileName))

	return extension == ".heic" || extension == ".heif"
}

func writeAtomically(target string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(target), uploadDirPerm); err != nil {
		return fmt.Errorf("creating upload directory: %w", err)
	}

	temp, err := os.CreateTemp(filepath.Dir(target), ".upload-*")
	if err != nil {
		return fmt.Errorf("storing upload: %w", err)
	}

	defer func() { _ = os.Remove(temp.Name()) }()

	if _, err := temp.Write(content); err != nil {
		_ = temp.Close()

		return fmt.Errorf("storing upload: %w", err)
	}

	if err := temp.Chmod(uploadFilePerm); err != nil {
		_ = temp.Close()

		return fmt.Errorf("storing upload: %w", err)
	}

	if err := temp.Close(); err != nil {
		return fmt.Errorf("storing upload: %w", err)
	}

	if err := os.Rename(temp.Name(), target); err != nil {
		return fmt.Errorf("storing upload: %w", err)
	}

	return nil
}

// sanitizeFileName keeps the base name for display and downloads, without paths or control characters.
func sanitizeFileName(name, extension string) string {
	base := filepath.Base(strings.ReplaceAll(name, "\\", "/"))

	cleaned := strings.Map(func(r rune) rune {
		if r < ' ' || r == '"' || r == '/' {
			return -1
		}

		return r
	}, base)

	if cleaned == "" || cleaned == "." {
		return "document" + extension
	}

	return cleaned
}

// UploadResponse is the stored document, plus earlier documents with the same content and, for a scanned
// receipt, the stored original photo.
type UploadResponse struct {
	store.Document

	DuplicateOf []store.Document `json:"duplicate_of"`
	Original    *store.Document  `json:"original"`
}

// Multipart fields of an upload: the receipt, and for a scan the unprocessed photo next to it.
const (
	uploadField   = "file"
	originalField = "original"
)

// uploadedFiles returns the receipt and the optional original photo of a multipart upload, both validated
// (stored, content-addressed) before anything is written to the database. The receipt is nil when the
// request has none.
func (h *Handler) uploadedFiles(c *gin.Context) (receipt, original *multipart.FileHeader, err error) {
	receipt, fileErr := c.FormFile(uploadField)
	if fileErr != nil {
		return nil, nil, nil
	}

	original, originalErr := c.FormFile(originalField)
	if originalErr != nil {
		original = nil
	}

	for _, header := range []*multipart.FileHeader{receipt, original} {
		if header == nil {
			continue
		}

		if _, err := h.documents.save(header); err != nil {
			return nil, nil, err
		}
	}

	return receipt, original, nil
}

// attachUpload stores the receipt (and the original photo of a scan) as documents of the expense.
func (h *Handler) attachUpload(
	ctx context.Context, header, originalHeader *multipart.FileHeader, expenseID int64,
) (*UploadResponse, error) {
	var original *store.Document

	if originalHeader != nil {
		stored, err := h.storeDocument(ctx, originalHeader, expenseID, store.DocumentKindOriginal, nil)
		if err != nil {
			return nil, err
		}

		original = stored
	}

	duplicates, err := h.duplicatesOf(ctx, header)
	if err != nil {
		return nil, err
	}

	var originalID *int64
	if original != nil {
		originalID = &original.ID
	}

	document, err := h.storeDocument(ctx, header, expenseID, "", originalID)
	if err != nil {
		return nil, err
	}

	return &UploadResponse{Document: *document, DuplicateOf: duplicates, Original: original}, nil
}

// readEInvoice returns the structured data of an e-invoice (XRechnung, ZUGFeRD / Factur-X PDF), or nil.
// `bilagsapparat einvoice inspect <file>` shows the details when a file is not recognized.
func (h *Handler) readEInvoice(stored *storedFile) *domain.EInvoice {
	if !slices.Contains([]string{"application/pdf", contentTypeXML, "application/xml"}, stored.ContentType) {
		return nil
	}

	invoice, err := einvoice.Parse(stored.content)
	if err != nil {
		h.logger.Info("upload holds no e-invoice", "file", stored.FileName, "reason", err.Error())

		return nil
	}

	h.logger.Info("e-invoice read", "file", stored.FileName, "format", invoice.Format,
		"number", invoice.Number, "seller", invoice.SellerName)

	return invoice
}

// duplicatesOf lists the documents that already have the content of the upload.
func (h *Handler) duplicatesOf(ctx context.Context, header *multipart.FileHeader) ([]store.Document, error) {
	stored, err := h.documents.save(header)
	if err != nil {
		return nil, err
	}

	duplicates, err := h.store.DocumentsBySHA256(ctx, stored.SHA256)
	if err != nil {
		return nil, err
	}

	if duplicates == nil {
		duplicates = []store.Document{}
	}

	return duplicates, nil
}

func (h *Handler) storeDocument(
	ctx context.Context, header *multipart.FileHeader, expenseID int64, kind string, originalID *int64,
) (*store.Document, error) {
	stored, err := h.documents.save(header)
	if err != nil {
		return nil, err
	}

	document := store.Document{
		ExpenseID:   &expenseID,
		Kind:        kind,
		OriginalID:  originalID,
		FileName:    stored.FileName,
		ContentType: stored.ContentType,
		Size:        stored.Size,
		SHA256:      stored.SHA256,
		StoragePath: stored.Path,
		EInvoice:    h.readEInvoice(stored),
	}
	if err := h.store.CreateDocument(ctx, &document); err != nil {
		return nil, err
	}

	return &document, nil
}

// respondUploadError maps storage errors to problems.
func (h *Handler) respondUploadError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, errUploadTooLarge):
		respondProblem(c, http.StatusRequestEntityTooLarge, err.Error())
	case errors.Is(err, errUploadNotAllowed):
		respondProblem(c, http.StatusUnsupportedMediaType, err.Error())
	default:
		h.respondStoreError(c, err)
	}
}

// serveDocument streams the file inline, with headers that keep the browser from interpreting it.
func (h *Handler) serveDocument(c *gin.Context, document *store.Document) {
	file, err := h.documents.open(document)
	if err != nil {
		h.logger.Error("Document file missing", "error", err, "document_id", document.ID)
		respondProblem(c, http.StatusNotFound, "file not found")

		return
	}

	defer func() { _ = file.Close() }()

	c.Header("Content-Type", document.ContentType)
	c.Header("Content-Disposition", `inline; filename="`+document.FileName+`"`)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "sandbox; default-src 'none'; img-src 'self'; style-src 'unsafe-inline'")
	c.Header("Cache-Control", "private, max-age=3600")
	c.Header("Content-Length", strconv.FormatInt(document.Size, 10))
	c.Status(http.StatusOK)

	if _, err := io.Copy(c.Writer, file); err != nil {
		h.logger.Warn("Streaming document failed", "error", err, "document_id", document.ID)
	}
}
