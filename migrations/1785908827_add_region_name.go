package migrations

import (
	"gofr.dev/pkg/gofr/migration"
)

const addRegionNameSQL = `ALTER TABLE region
	ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';`

func addRegionName() migration.Migrate {
	return migration.Migrate{
		UP: func(d migration.Datasource) error {
			_, err := d.SQL.Exec(addRegionNameSQL)

			return err
		},
	}
}
