package migrations

import (
	"gofr.dev/pkg/gofr/migration"
)

const addRoadPointsSQL = `ALTER TABLE road
	ADD COLUMN IF NOT EXISTS points JSONB NOT NULL DEFAULT '[]'::jsonb;`

func addRoadPoints() migration.Migrate {
	return migration.Migrate{
		UP: func(d migration.Datasource) error {
			_, err := d.SQL.Exec(addRoadPointsSQL)

			return err
		},
	}
}
