package repository

import (
	"collab-editor/internal/models"
	"database/sql"
	"fmt"
)

type DocumentRepository struct {
	DB *sql.DB
}

func NewDocumentRepository(db *sql.DB) *DocumentRepository {
	return &DocumentRepository{DB: db}
}

func (r *DocumentRepository) CreateDocument(doc *models.Document) error {
	query := `INSERT INTO documents (id, title, content, version) VALUES ($1, $2, $3, $4)`
	_, err := r.DB.Exec(query, doc.ID, doc.Title, doc.Content, doc.Version)
	if err != nil {
		return fmt.Errorf("failed to create document: %v", err)
	}
	return nil
}

func (r *DocumentRepository) GetAllDocuments() ([]models.Document, error) {
	query := `SELECT id, title FROM documents`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query documents: %v", err)
	}
	defer rows.Close()

	var docs []models.Document
	for rows.Next() {
		var doc models.Document
		if err := rows.Scan(&doc.ID, &doc.Title); err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func (r *DocumentRepository) GetDocumentByID(id string) (*models.Document, error) {
	query := `SELECT id, title, content, version FROM documents WHERE id = $1`
	row := r.DB.QueryRow(query, id)

	var doc models.Document
	if err := row.Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Version); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, fmt.Errorf("failed to get document: %v", err)
	}
	return &doc, nil
}

func (r *DocumentRepository) DeleteDocument(id string) error {
	query := `DELETE FROM documents WHERE id = $1`
	result, err := r.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete document: %v", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *DocumentRepository) UpdateDocument(doc *models.Document) error {
	query := `UPDATE documents SET content = $1, version = $2 WHERE id = $3`
	_, err := r.DB.Exec(query, doc.Content, doc.Version, doc.ID)
	if err != nil {
		return fmt.Errorf("failed to update document: %v", err)
	}
	return nil
}
