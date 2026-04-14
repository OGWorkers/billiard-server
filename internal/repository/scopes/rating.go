package scopes

import "gorm.io/gorm"

func ScopeRatingLeaderboard(categoryID int64) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.
			Table("users u").
			Select(`
				u.id,
				u.first_name,
				u.last_name,
				u.photo_url,
				u.city,

				COALESCE(r.value, 1000) as rating,

				COALESCE(ps.wins, 0) as wins,
				COALESCE(ps.matches_played, 0) as matches,

				CASE 
					WHEN COALESCE(ps.matches_played, 0) = 0 THEN 0
					ELSE (COALESCE(ps.wins, 0) * 100 / COALESCE(ps.matches_played, 1))
				END as wins_procent
			`).
			Joins(`
				LEFT JOIN ratings r 
				ON r.user_id = u.id 
				AND r.rating_category_id = ?
			`, categoryID).
			Joins(`
				LEFT JOIN player_stats ps 
				ON ps.user_id = u.id
			`)
	}
}
