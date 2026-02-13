package handlers

import (
    "collab-editor/internal/models"
    "collab-editor/internal/repository"
    "crypto/rand"
    "database/sql"
    "encoding/hex"
    "encoding/json"
    "net/http"

    "github.com/gorilla/mux"
)

type DocumentHandler struct {
    Repo *repository.DocumentRepository
}

func NewDocumentHandler(repo *repository.DocumentRepository) *DocumentHandler {
    return &DocumentHandler{Repo: repo}
}

type CreateDocumentRequest struct {
    Title   string `json:"title"`
    Content string `json:"content"`
}

func (h *DocumentHandler) CreateDocument(w http.ResponseWriter, r *http.Request) {
    var req CreateDocumentRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    id := generateID()

    doc := &models.Document{
        ID:      id,
        Title:   req.Title,
        Content: req.Content,
        Version: 0,
    }

    if err := h.Repo.CreateDocument(doc); err != nil {
        http.Error(w, "Failed to create document", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(doc)
}

func (h *DocumentHandler) ListDocuments(w http.ResponseWriter, r *http.Request) {
    docs, err := h.Repo.GetAllDocuments()
    if err != nil {
        http.Error(w, "Failed to list documents", http.StatusInternalServerError)
        return
    }
    // Ensure we return an empty array instead of null
    if docs == nil {
        docs = []models.Document{}
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(docs)
}

func (h *DocumentHandler) GetDocument(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := vars["documentId"]

    doc, err := h.Repo.GetDocumentByID(id)
    if err != nil {
        http.Error(w, "Failed to retrieve document", http.StatusInternalServerError)
        return
    }
    if doc == nil {
        http.Error(w, "Document not found", http.StatusNotFound)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(doc)
}

func (h *DocumentHandler) DeleteDocument(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := vars["documentId"]

    err := h.Repo.DeleteDocument(id)
    if err != nil {
        if err == sql.ErrNoRows {
             http.Error(w, "Document not found", http.StatusNotFound)
             return
        }
        http.Error(w, "Failed to delete document", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusNoContent)
}

func generateID() string {
    b := make([]byte, 16)
    rand.Read(b)
    return hex.EncodeToString(b)
}
