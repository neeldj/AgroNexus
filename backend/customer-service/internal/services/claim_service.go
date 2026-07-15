package services

import (
	"database/sql"
"github.com/google/uuid"
	"github.com/agrisompo/customer-service/internal/models"
)

type ClaimService struct {
	db *sql.DB
}

func NewClaimService(db *sql.DB) *ClaimService {
	return &ClaimService{
		db: db,
	}
}

func (s *ClaimService) CreateClaim(
	req models.CreateClaimRequest,
) error {

	query := `
	INSERT INTO claims
	(
		id,
		policy_id,
		loss_type,
		description,
		estimated_loss,
		status
	)
	VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.Exec(
		query,
		uuid.New().String(),
		req.PolicyID,
		req.LossType,
		req.Description,
		req.EstimatedLoss,
		"Submitted",
	)

	return err
}
func (s *ClaimService) GetClaimsByPolicy(
	policyID string,
) ([]models.Claim, error) {

	rows, err := s.db.Query(`
	SELECT
		id,
		policy_id,
		loss_type,
		description,
		estimated_loss,
		status,
		created_at,
		updated_at
	FROM claims
	WHERE policy_id = ?
	ORDER BY created_at DESC
	`, policyID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var claims []models.Claim

	for rows.Next() {

		var claim models.Claim

		err := rows.Scan(
			&claim.ID,
			&claim.PolicyID,
			&claim.LossType,
			&claim.Description,
			&claim.EstimatedLoss,
			&claim.Status,
			&claim.CreatedAt,
			&claim.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		claims = append(claims, claim)
	}

	return claims, nil
}

func (s *ClaimService) GetClaimByID(
	id string,
) (*models.Claim, error) {

	var claim models.Claim

	err := s.db.QueryRow(`
	SELECT
		id,
		policy_id,
		loss_type,
		description,
		estimated_loss,
		status,
		created_at,
		updated_at
	FROM claims
	WHERE id = ?
	`, id).Scan(
		&claim.ID,
		&claim.PolicyID,
		&claim.LossType,
		&claim.Description,
		&claim.EstimatedLoss,
		&claim.Status,
		&claim.CreatedAt,
		&claim.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &claim, nil
}
func (s *ClaimService) WithdrawClaim(
	id string,
) error {

	result, err := s.db.Exec(`
		UPDATE claims
		SET status = 'Withdrawn'
		WHERE id = ?
	`, id)

	if err != nil {
		return err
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

func (s *ClaimService) GetClaimsByFarmer(
	farmerID string,
) ([]models.Claim, error) {

	rows, err := s.db.Query(`
	SELECT
		c.id,
		c.policy_id,
		c.loss_type,
		c.description,
		c.estimated_loss,
		c.status,
		c.created_at,
		c.updated_at
	FROM claims c
	JOIN policies p
		ON c.policy_id = p.id
	WHERE p.farmer_id = ?
	ORDER BY c.created_at DESC
	`, farmerID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var claims []models.Claim

	for rows.Next() {

		var claim models.Claim

		err := rows.Scan(
			&claim.ID,
			&claim.PolicyID,
			&claim.LossType,
			&claim.Description,
			&claim.EstimatedLoss,
			&claim.Status,
			&claim.CreatedAt,
			&claim.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		claims = append(claims, claim)
	}

	return claims, nil
}


func (s *ClaimService) GetClaimDocuments(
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

// GetAllClaims returns all claims with policy and farmer details (for underwriter)
func (s *ClaimService) GetAllClaims() ([]models.FullClaim, error) {

	rows, err := s.db.Query(`
	SELECT
		c.id,
		c.policy_id,
		p.policy_number,
		p.farmer_id,
		f.name,
		p.crop_type,
		c.loss_type,
		c.description,
		c.estimated_loss,
		c.status,
		c.created_at,
		c.updated_at
	FROM claims c
	JOIN policies p ON c.policy_id = p.id
	LEFT JOIN farmers f ON p.farmer_id = f.id
	ORDER BY c.created_at DESC
	`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var claims []models.FullClaim

	for rows.Next() {
		var claim models.FullClaim
		err := rows.Scan(
			&claim.ID,
			&claim.PolicyID,
			&claim.PolicyNumber,
			&claim.FarmerID,
			&claim.FarmerName,
			&claim.CropType,
			&claim.LossType,
			&claim.Description,
			&claim.EstimatedLoss,
			&claim.Status,
			&claim.CreatedAt,
			&claim.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		claims = append(claims, claim)
	}

	return claims, nil
}

// UpdateClaimStatus updates the status of a claim (for underwriter)
func (s *ClaimService) UpdateClaimStatus(id string, status string) error {

	result, err := s.db.Exec(`
		UPDATE claims
		SET status = ?
		WHERE id = ?
	`, status, id)

	if err != nil {
		return err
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

func (s *ClaimService) GetFarmerIDByUserID(userID string) (string, error) {
	var farmerID string

	err := s.db.QueryRow(
		`SELECT id FROM farmers WHERE user_id = ?`,
		userID,
	).Scan(&farmerID)

	if err != nil {
		return "", err
	}

	return farmerID, nil
}