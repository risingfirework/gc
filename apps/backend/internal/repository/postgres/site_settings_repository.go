package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

const siteSettingsColumns = `platform_name,platform_tagline,logo_data_url,favicon_data_url,support_email,help_content,whatsapp,support_phone,business_address,instagram_url,youtube_url,youtube_videos,hero_interval_ms,catalog_interval_ms,default_package_validity_days,default_exam_duration_minutes,default_exam_total_questions,default_passing_score,minimum_sell_package_price,hero_slides,updated_at`

func scanScoreCategories(ctx context.Context, pool *pgxpool.Pool, out *[]domain.ScoreCategory) error {
	rows, err := pool.Query(ctx, `SELECT id::text, nama, min_score, tone, is_passing, sort_order FROM score_categories ORDER BY sort_order DESC, min_score DESC, nama`)
	if err != nil {
		return fmt.Errorf("score categories: %w", err)
	}
	defer rows.Close()
	*out = []domain.ScoreCategory{}
	for rows.Next() {
		var item domain.ScoreCategory
		if err := rows.Scan(&item.ID, &item.Nama, &item.MinScore, &item.Tone, &item.IsPassing, &item.SortOrder); err != nil {
			return fmt.Errorf("scan score category: %w", err)
		}
		*out = append(*out, item)
	}
	return rows.Err()
}

func (r *AdminRepository) ListScoreCategories(ctx context.Context) ([]domain.ScoreCategory, error) {
	var items []domain.ScoreCategory
	if err := scanScoreCategories(ctx, r.db, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *TeacherRepository) ListScoreCategories(ctx context.Context) ([]domain.ScoreCategory, error) {
	var items []domain.ScoreCategory
	if err := scanScoreCategories(ctx, r.db, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// replaceScoreCategories menyimpan ambang kategori sekaligus menyelaraskan
// passing_score semua ujian yang memakai mode kategori.
func replaceScoreCategories(ctx context.Context, pool *pgxpool.Pool, categories []domain.ScoreCategory) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin score categories: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `DELETE FROM score_categories`); err != nil {
		return fmt.Errorf("delete score categories: %w", err)
	}
	for _, category := range categories {
		if _, err := tx.Exec(ctx, `INSERT INTO score_categories(id,nama,min_score,tone,is_passing,sort_order) VALUES(NULLIF($1,'')::uuid,$2,$3,$4,$5,$6)`, category.ID, category.Nama, category.MinScore, category.Tone, category.IsPassing, category.SortOrder); err != nil {
			return fmt.Errorf("insert score category: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE exams SET passing_score = (SELECT min_score FROM score_categories WHERE is_passing) WHERE passing_mode = 'category' AND EXISTS (SELECT 1 FROM score_categories WHERE is_passing)`); err != nil {
		return fmt.Errorf("sync category passing score: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit score categories: %w", err)
	}
	return nil
}

func (r *AdminRepository) GetSiteSettings(ctx context.Context) (*domain.SiteSettings, error) {
	var item domain.SiteSettings
	var slides, videos []byte
	if err := r.db.QueryRow(ctx, `SELECT `+siteSettingsColumns+` FROM site_settings WHERE singleton=TRUE`).Scan(&item.PlatformName, &item.PlatformTagline, &item.LogoDataURL, &item.FaviconDataURL, &item.SupportEmail, &item.HelpContent, &item.WhatsApp, &item.SupportPhone, &item.BusinessAddress, &item.InstagramURL, &item.YouTubeURL, &videos, &item.HeroIntervalMS, &item.CatalogIntervalMS, &item.DefaultPackageValidityDays, &item.DefaultExamDurationMinutes, &item.DefaultExamTotalQuestions, &item.DefaultPassingScore, &item.MinimumSellPackagePrice, &slides, &item.UpdatedAt); err != nil {
		return nil, fmt.Errorf("site settings: %w", err)
	}
	if err := json.Unmarshal(slides, &item.HeroSlides); err != nil {
		return nil, fmt.Errorf("decode hero slides: %w", err)
	}
	if err := json.Unmarshal(videos, &item.YouTubeVideos); err != nil {
		return nil, fmt.Errorf("decode youtube videos: %w", err)
	}
	if err := scanScoreCategories(ctx, r.db, &item.ScoreCategories); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *AdminRepository) UpdateSiteSettings(ctx context.Context, input domain.SiteSettings) (*domain.SiteSettings, error) {
	slides, err := json.Marshal(input.HeroSlides)
	if err != nil {
		return nil, fmt.Errorf("encode hero slides: %w", err)
	}
	videos, err := json.Marshal(input.YouTubeVideos)
	if err != nil {
		return nil, fmt.Errorf("encode youtube videos: %w", err)
	}
	const query = `UPDATE site_settings SET platform_name=$1,platform_tagline=$2,logo_data_url=$3,favicon_data_url=$4,support_email=$5,help_content=$6,whatsapp=$7,support_phone=$8,business_address=$9,instagram_url=$10,youtube_url=$11,youtube_videos=$12,hero_interval_ms=$13,catalog_interval_ms=$14,default_package_validity_days=$15,default_exam_duration_minutes=$16,default_exam_total_questions=$17,default_passing_score=$18,minimum_sell_package_price=$19,hero_slides=$20,updated_at=NOW() WHERE singleton=TRUE RETURNING ` + siteSettingsColumns
	var item domain.SiteSettings
	var rawSlides, rawVideos []byte
	if err := r.db.QueryRow(ctx, query, input.PlatformName, input.PlatformTagline, input.LogoDataURL, input.FaviconDataURL, input.SupportEmail, input.HelpContent, input.WhatsApp, input.SupportPhone, input.BusinessAddress, input.InstagramURL, input.YouTubeURL, videos, input.HeroIntervalMS, input.CatalogIntervalMS, input.DefaultPackageValidityDays, input.DefaultExamDurationMinutes, input.DefaultExamTotalQuestions, input.DefaultPassingScore, input.MinimumSellPackagePrice, slides).Scan(&item.PlatformName, &item.PlatformTagline, &item.LogoDataURL, &item.FaviconDataURL, &item.SupportEmail, &item.HelpContent, &item.WhatsApp, &item.SupportPhone, &item.BusinessAddress, &item.InstagramURL, &item.YouTubeURL, &rawVideos, &item.HeroIntervalMS, &item.CatalogIntervalMS, &item.DefaultPackageValidityDays, &item.DefaultExamDurationMinutes, &item.DefaultExamTotalQuestions, &item.DefaultPassingScore, &item.MinimumSellPackagePrice, &rawSlides, &item.UpdatedAt); err != nil {
		return nil, fmt.Errorf("update site settings: %w", err)
	}
	if err := json.Unmarshal(rawSlides, &item.HeroSlides); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(rawVideos, &item.YouTubeVideos); err != nil {
		return nil, err
	}
	if len(input.ScoreCategories) > 0 {
		if err := replaceScoreCategories(ctx, r.db, input.ScoreCategories); err != nil {
			return nil, err
		}
	}
	if err := scanScoreCategories(ctx, r.db, &item.ScoreCategories); err != nil {
		return nil, err
	}
	return &item, nil
}
