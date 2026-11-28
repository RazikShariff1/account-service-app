package migrations

import (
	"gofr.dev/pkg/gofr/migration"
)

// One coverage region (polygon) per masjid.
const createRegionSQL = `CREATE TABLE IF NOT EXISTS region (
	m_id 		INT 		PRIMARY KEY REFERENCES m(id),
	points 		JSONB 		NOT NULL DEFAULT '[]'::jsonb,
	created_at 	TIMESTAMP 	NOT NULL DEFAULT now(),
	updated_at 	TIMESTAMP 	NOT NULL DEFAULT now()
);`

func createTableRegion() migration.Migrate {
	return migration.Migrate{
		UP: func(d migration.Datasource) error {
			_, err := d.SQL.Exec(createRegionSQL)

			return err
		},
	}
}
