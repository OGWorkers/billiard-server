package database

import "gorm.io/gorm"

// MigrateAnnouncementSchema переносит данные из устаревших колонок (если они ещё есть в БД)
// после AutoMigrate. Не добавляет колонки вручную — схему задаёт GORM по модели.
func MigrateAnnouncementSchema(db *gorm.DB) error {
	stmts := []string{
		`DO $$
		BEGIN
			IF EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_schema = current_schema()
					AND table_name = 'announcements'
					AND column_name = 'training_level'
			) THEN
				UPDATE announcements SET student_skill_level = TRIM(training_level)
				WHERE (student_skill_level IS NULL OR student_skill_level = '')
					AND training_level IS NOT NULL AND TRIM(training_level) <> '';
			END IF;
		END $$;`,
		`DO $$
		BEGIN
			IF EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_schema = current_schema()
					AND table_name = 'announcements'
					AND column_name = 'cue_trimming'
			) THEN
				UPDATE announcements SET cue_cut = TRIM(cue_trimming)
				WHERE (cue_cut IS NULL OR cue_cut = '')
					AND cue_trimming IS NOT NULL AND TRIM(cue_trimming) <> '';
			END IF;
		END $$;`,
		`DO $$
		BEGIN
			IF EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_schema = current_schema()
					AND table_name = 'announcements'
					AND column_name = 'action_type'
			) THEN
				UPDATE announcements SET action_type = NULL WHERE subcategory = 'master';
			END IF;
		END $$;`,
	}
	for _, q := range stmts {
		if err := db.Exec(q).Error; err != nil {
			return err
		}
	}
	return nil
}
