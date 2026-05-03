package repository

import (
	"database/sql"
	"fmt"
	"strings"
)

// Константы каталога клубов (используются также сервисом для ответа API).
const (
	ClubCatalogDefaultLimit = 20
	ClubCatalogMaxLimit     = 100
)

// ClubCatalogFilters — фильтры каталога клубов (одна строка на клуб).
type ClubCatalogFilters struct {
	ManagerID *int64
	Country   *string
	City      *string
	Q         *string

	Page       int
	Limit      int
	ByActivity bool
}

// ClubCatalogRow — результат списка после JOIN агрегатов и выбора витринного филиала.
type ClubCatalogRow struct {
	ID          int64
	Slug        string
	Name        string
	Description string
	Country     string

	PhotoURL         sql.NullString
	ClubContact sql.NullString
	BranchCount int64
	DisplayCity    sql.NullString
	DisplayAddress sql.NullString
	DisplayLat     sql.NullFloat64
	DisplayLng     sql.NullFloat64
	BranchContact  sql.NullString
}

func likePattern(q string) string {
	q = strings.ReplaceAll(q, `\`, `\\`)
	q = strings.ReplaceAll(q, `%`, `\%`)
	q = strings.ReplaceAll(q, `_`, `\_`)
	return "%" + q + "%"
}

func (r *ClubRepository) buildCatalogWhere(f *ClubCatalogFilters) (string, []any) {
	var b strings.Builder
	var args []any

	b.WriteString(" WHERE 1=1 ")

	if f.ManagerID != nil {
		b.WriteString(" AND EXISTS (SELECT 1 FROM club_managers cm WHERE cm.club_id = c.id AND cm.user_id = ?) ")
		args = append(args, *f.ManagerID)
	}
	if f.Country != nil {
		ct := strings.TrimSpace(*f.Country)
		if ct != "" {
			b.WriteString(" AND LOWER(c.country) = LOWER(?) ")
			args = append(args, ct)
		}
	}
	if f.City != nil {
		ci := strings.TrimSpace(*f.City)
		if ci != "" {
			b.WriteString(` AND (
				LOWER(TRIM(c.city)) = LOWER(TRIM(?)) OR
				EXISTS (
					SELECT 1 FROM club_branches cb_c
					WHERE cb_c.club_id = c.id AND LOWER(TRIM(cb_c.city)) = LOWER(TRIM(?))
				)
			) `)
			args = append(args, ci, ci)
		}
	}
	if f.Q != nil {
		q := strings.TrimSpace(*f.Q)
		if q != "" {
			pat := likePattern(q)
			b.WriteString(` AND (
				c.name ILIKE ? ESCAPE '\' OR
				EXISTS (
					SELECT 1 FROM club_branches cb_q
					WHERE cb_q.club_id = c.id AND (
						cb_q.city ILIKE ? ESCAPE '\' OR cb_q.address ILIKE ? ESCAPE '\'
					)
				)
			) `)
			args = append(args, pat, pat, pat)
		}
	}

	return b.String(), args
}

func (r *ClubRepository) catalogHasFilter(f *ClubCatalogFilters) (hasCity bool, city string, hasQ bool, qPattern string) {
	if f.City != nil {
		city = strings.TrimSpace(*f.City)
		if city != "" {
			hasCity = true
		}
	}
	if f.Q != nil {
		q := strings.TrimSpace(*f.Q)
		if q != "" {
			hasQ = true
			qPattern = likePattern(q)
		}
	}
	return hasCity, city, hasQ, qPattern
}

// ListCatalog — пагинированный каталог: один ряд на клуб, branch_count и витринный филиал.
func (r *ClubRepository) ListCatalog(f ClubCatalogFilters) ([]ClubCatalogRow, int64, error) {
	if f.Limit <= 0 {
		f.Limit = ClubCatalogDefaultLimit
	}
	if f.Limit > ClubCatalogMaxLimit {
		f.Limit = ClubCatalogMaxLimit
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	offset := (f.Page - 1) * f.Limit

	whereSQL, whereArgs := r.buildCatalogWhere(&f)

	countQuery := "SELECT COUNT(DISTINCT c.id) FROM clubs c" + whereSQL
	var total int64
	if err := r.db.Raw(countQuery, whereArgs...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	hasCity, city, hasQ, qPattern := r.catalogHasFilter(&f)
	hasFilter := hasCity || hasQ

	var lateralOrder string
	var lateralArgs []any
	if hasFilter {
		// Сначала совпадение по городу (если задан), затем по q в филиале, затем главный филиал.
		lateralOrder = ` ORDER BY
			CASE WHEN ? THEN CASE WHEN LOWER(TRIM(cb.city)) = LOWER(TRIM(?)) THEN 0 ELSE 1 END ELSE 0 END,
			CASE WHEN ? THEN CASE WHEN cb.city ILIKE ? ESCAPE '\' OR cb.address ILIKE ? ESCAPE '\' THEN 0 ELSE 1 END ELSE 0 END,
			cb.is_primary DESC,
			cb.id ASC
			LIMIT 1`
		lateralArgs = []any{hasCity, city, hasQ, qPattern, qPattern}
	} else {
		lateralOrder = ` ORDER BY cb.is_primary DESC, cb.id ASC LIMIT 1`
	}

	dataQuery := fmt.Sprintf(`
		SELECT
			c.id, c.slug, c.name, c.description, c.country, c.photo_url, c.contact_phone,
			(SELECT COUNT(*)::bigint FROM club_branches b WHERE b.club_id = c.id) AS branch_count,
			COALESCE(disp.city, c.city) AS display_city,
			COALESCE(disp.address, c.address) AS display_address,
			COALESCE(disp.latitude, c.latitude) AS display_lat,
			COALESCE(disp.longitude, c.longitude) AS display_lng,
			disp.contact_phone AS branch_contact
		FROM clubs c
		LEFT JOIN LATERAL (
			SELECT cb.city, cb.address, cb.latitude, cb.longitude, cb.contact_phone
			FROM club_branches cb
			WHERE cb.club_id = c.id
			%s
		) disp ON true
		LEFT JOIN (
			SELECT club_id, COUNT(*)::bigint AS tc FROM tournaments GROUP BY club_id
		) tour_cnt ON tour_cnt.club_id = c.id
	`, lateralOrder)

	dataQuery += whereSQL

	if f.ByActivity {
		dataQuery += ` ORDER BY COALESCE(tour_cnt.tc, 0) DESC, c.created_at DESC, c.id DESC `
	} else {
		dataQuery += ` ORDER BY c.created_at DESC, c.id DESC `
	}

	dataQuery += ` LIMIT ? OFFSET ? `

	args := make([]any, 0, len(lateralArgs)+len(whereArgs)+2)
	args = append(args, lateralArgs...)
	args = append(args, whereArgs...)
	args = append(args, f.Limit, offset)

	var rows []ClubCatalogRow
	if err := r.db.Raw(dataQuery, args...).Scan(&rows).Error; err != nil {
		return nil, 0, err
	}

	return rows, total, nil
}
