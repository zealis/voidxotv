package billing

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type AccessResult struct {
	ContentID   int64  `json:"content_id"`
	Unlocked    bool   `json:"unlocked"`
	AccessMode  string `json:"access_mode"`
	PriceAmount int64  `json:"price_amount"`
	Currency    string `json:"currency,omitempty"`
}

func (s *Service) Access(ctx context.Context, contentID, viewerID int64) (AccessResult, error) {
	var authorID int64
	var state, review, visibility string
	if err := s.repo.db.QueryRow(ctx, `
		SELECT author_id, publish_state, review_status, visibility FROM contents WHERE id=$1`, contentID).
		Scan(&authorID, &state, &review, &visibility); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AccessResult{}, ErrContentNotFound
		}
		return AccessResult{}, err
	}
	if state != "published" || review != "approved" || (visibility != "public" && viewerID != authorID) {
		return AccessResult{}, ErrContentNotFound
	}
	var result AccessResult
	err := s.repo.db.QueryRow(ctx, `
		SELECT COALESCE(p.access_mode,'free'), COALESCE(p.price_amount,0),
		       ($2 > 0 AND EXISTS (SELECT 1 FROM content_entitlements e
		                           WHERE e.content_id=$1 AND e.user_id=$2))
		FROM contents c LEFT JOIN content_pricing p ON p.content_id=c.id
		WHERE c.id=$1`, contentID, viewerID).Scan(&result.AccessMode, &result.PriceAmount, &result.Unlocked)
	if err != nil {
		return AccessResult{}, err
	}
	result.ContentID = contentID
	if viewerID == authorID || result.AccessMode == "free" {
		result.Unlocked = true
	}
	if result.AccessMode != "free" {
		result.Currency = result.AccessMode
	}
	return result, nil
}

func (s *Service) CanAccessMedia(ctx context.Context, contentID, viewerID int64) (bool, error) {
	access, err := s.Access(ctx, contentID, viewerID)
	return access.Unlocked, err
}

func (s *Service) AccessBatch(ctx context.Context, contentIDs []int64, viewerID int64) (map[int64]AccessResult, error) {
	result := map[int64]AccessResult{}
	if len(contentIDs) == 0 {
		return result, nil
	}
	rows, err := s.repo.db.Query(ctx, `
		SELECT c.id, c.author_id, c.visibility, COALESCE(p.access_mode,'free'), COALESCE(p.price_amount,0),
		       ($2 > 0 AND EXISTS (SELECT 1 FROM content_entitlements e
		                           WHERE e.content_id=c.id AND e.user_id=$2))
		FROM contents c LEFT JOIN content_pricing p ON p.content_id=c.id
		WHERE c.id = ANY($1::bigint[])`, contentIDs, viewerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var item AccessResult
		var authorID int64
		var visibility string
		var entitled bool
		if err := rows.Scan(&item.ContentID, &authorID, &visibility, &item.AccessMode, &item.PriceAmount, &entitled); err != nil {
			return nil, err
		}
		if visibility != "public" && viewerID != authorID {
			continue
		}
		item.Unlocked = entitled || viewerID == authorID || item.AccessMode == "free"
		if item.AccessMode != "free" {
			item.Currency = item.AccessMode
		}
		result[item.ContentID] = item
	}
	return result, rows.Err()
}
