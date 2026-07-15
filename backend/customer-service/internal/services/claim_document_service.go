package services

import (
	"database/sql"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/agrisompo/customer-service/internal/models"
)

type ClaimDocumentService struct {
	db *sql.DB
}

func NewClaimDocumentService(
	db *sql.DB,
) *ClaimDocumentService {

	return &ClaimDocumentService{
		db: db,
	}
}

func (s *ClaimDocumentService) SaveDocument(
	claimID string,
	fileName string,
	filePath string,
) error {

	id := uuid.New().String()

	_, err := s.db.Exec(`
		INSERT INTO claim_documents(
			id,
			claim_id,
			file_name,
			file_path
		)
		VALUES(?,?,?,?)
	`,
		id,
		claimID,
		fileName,
		filePath,
	)

	return err
}

func (s *ClaimDocumentService) GetDocuments(
	claimID string,
) ([]models.ClaimDocument, error) {

	rows, err := s.db.Query(`
		SELECT
			id,
			claim_id,
			file_name,
			file_path,
			uploaded_at
		FROM claim_documents
		WHERE claim_id = ?
		ORDER BY uploaded_at DESC
	`, claimID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var docs []models.ClaimDocument

	for rows.Next() {

		var doc models.ClaimDocument

		err := rows.Scan(
			&doc.ID,
			&doc.ClaimID,
			&doc.FileName,
			&doc.FilePath,
			&doc.UploadedAt,
		)

		if err != nil {
			return nil, err
		}

		docs = append(docs, doc)
	}

	return docs, nil
}

func EnsureUploadDirectory() error {

	return os.MkdirAll(
		filepath.Join("uploads", "claims"),
		0755,
	)
}
