package content

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/yejie/voidxotv/internal/platform/database"
)

func (s *Service) Pin(ctx context.Context, contentID, authorID int64) (Content, error) {
	return s.repo.Pin(ctx, contentID, authorID)
}

func (r *Repository) Pin(ctx context.Context, contentID, authorID int64) (Content, error) {
	var slug string
	err := database.WithTx(ctx, r.db, func(tx pgx.Tx) error {
		var ownerID int64
		var kind, state, review, visibility, origin, sourceURL string
		var feedEligible, recommendEligible bool
		err := tx.QueryRow(ctx, `
			SELECT author_id, type, publish_state, review_status, visibility, origin,
			       COALESCE(source_url, ''), feed_eligible, recommend_eligible, slug
			FROM contents WHERE id=$1 FOR UPDATE`, contentID).Scan(
			&ownerID, &kind, &state, &review, &visibility, &origin,
			&sourceURL, &feedEligible, &recommendEligible, &slug)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if ownerID != authorID {
			return ErrNotFound
		}
		if kind != "video" || state != "published" || review != "approved" ||
			visibility != "public" || !feedEligible || !recommendEligible {
			return ErrNotPinnable
		}
		if origin == "external_direct" {
			if sourceURL == "" {
				return ErrNotPinnable
			}
		} else {
			var playable bool
			if err := tx.QueryRow(ctx, `
				SELECT EXISTS (SELECT 1 FROM artifact_manifests WHERE content_id=$1)`, contentID).
				Scan(&playable); err != nil {
				return err
			}
			if !playable {
				return ErrNotPinnable
			}
		}
		if _, err := tx.Exec(ctx, `
			UPDATE contents SET pinned_at=now(), updated_at=now() WHERE id=$1`, contentID); err != nil {
			return err
		}
		return enqueueContentUpdate(ctx, tx, contentID, slug)
	})
	if err != nil {
		return Content{}, err
	}
	return r.GetByID(ctx, contentID)
}
