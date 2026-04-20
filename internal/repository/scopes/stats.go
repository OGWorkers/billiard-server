package scopes

import "gorm.io/gorm"

// TODO: rework RANK() OVER (ORDER BY ps.rating DESC, u.id ASC) as rank
func ScopeRatingLeaderboard(categoryID int64) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.
			Table("users u").
			Select(`
				u.id,
				u.first_name,
				u.last_name,
				u.photo_url,
				u.country_code,
				u.city,
				ps.rating,
				ps.wins,
				ps.matches_played as matches,
				CASE 
					WHEN ps.matches_played = 0 THEN 0
					ELSE (ps.wins * 100 / ps.matches_played)
				END as wins_procent,
				RANK() OVER (ORDER BY ps.rating DESC, u.id ASC) as rank
			`).
			Joins(`
				INNER JOIN player_stats ps 
				ON ps.user_id = u.id
				AND ps.rating_category_id = ?
			`, categoryID)
	}
}
