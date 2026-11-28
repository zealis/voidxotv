package content

import (
	"context"
	"fmt"
	"regexp"

	"github.com/jackc/pgx/v5"
)

// ContentLabel 是公开展示的固定内容声明；与可检索的普通 tags 分离。
type ContentLabel struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

var labelSlugPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

func labelSlugSlice(input *string) []string {
	if input == nil {
		return nil
	}
	if *input == "" {
		return []string{}
	}
	return []string{*input}
}

func (r *Repository) LabelDefinitions(ctx context.Context) ([]ContentLabel, error) {
	rows, err := r.db.Query(ctx, `
		SELECT slug, name, position
		FROM content_label_definitions
		WHERE status = 'active'
		ORDER BY position, slug`)
	if err != nil {
		return nil, fmt.Errorf("content: list label definitions: %w", err)
	}
	defer rows.Close()
	result := make([]ContentLabel, 0)
	for rows.Next() {
		var label ContentLabel
		if err := rows.Scan(&label.Slug, &label.Name, &label.Position); err != nil {
			return nil, fmt.Errorf("content: scan label definition: %w", err)
		}
		result = append(result, label)
	}
	return result, rows.Err()
}

func (r *Repository) LabelsFor(ctx context.Context, contentIDs []int64) (map[int64][]ContentLabel, error) {
	return labelsFor(ctx, r.db, contentIDs)
}

type labelQuerier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func labelsFor(ctx context.Context, querier labelQuerier, contentIDs []int64) (map[int64][]ContentLabel, error) {
	result := make(map[int64][]ContentLabel, len(contentIDs))
	if len(contentIDs) == 0 {
		return result, nil
	}
	rows, err := querier.Query(ctx, `
		SELECT DISTINCT ON (cl.content_id) cl.content_id, d.slug, d.name, d.position
		FROM content_labels cl
		JOIN content_label_definitions d ON d.slug = cl.label_slug
		WHERE cl.content_id = ANY($1::bigint[]) AND d.status = 'active'
		ORDER BY cl.content_id, d.position, d.slug`, contentIDs)
	if err != nil {
		return nil, fmt.Errorf("content: list labels: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var contentID int64
		var label ContentLabel
		if err := rows.Scan(&contentID, &label.Slug, &label.Name, &label.Position); err != nil {
			return nil, fmt.Errorf("content: scan label: %w", err)
		}
		result[contentID] = append(result[contentID], label)
	}
	return result, rows.Err()
}

func replaceLabels(ctx context.Context, tx pgx.Tx, contentID int64, slugs []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM content_labels WHERE content_id = $1`, contentID); err != nil {
		return fmt.Errorf("content: clear labels: %w", err)
	}
	if len(slugs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO content_labels (content_id, label_slug)
		SELECT $1, d.slug
		FROM unnest($2::text[]) AS requested(slug)
		JOIN content_label_definitions d ON d.slug = requested.slug AND d.status = 'active'
		ON CONFLICT DO NOTHING`, contentID, slugs); err != nil {
		return fmt.Errorf("content: replace labels: %w", err)
	}
	return nil
}
