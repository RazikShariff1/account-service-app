package migrations

import (
	"gofr.dev/pkg/gofr/migration"
)

// Allow many zones per masjid: surrogate id key, m_id becomes a plain FK,
// and a zone name is unique within its masjid.
const regionMultiplePerMSQL = `
ALTER TABLE region ADD COLUMN IF NOT EXISTS id SERIAL;
ALTER TABLE region DROP CONSTRAINT IF EXISTS region_pkey;
ALTER TABLE region ADD PRIMARY KEY (id);
CREATE UNIQUE INDEX IF NOT EXISTS region_m_id_name_key ON region (m_id, name);`

func regionMultiplePerM() migration.Migrate {
	return migration.Migrate{
		UP: func(d migration.Datasource) error {
			_, err := d.SQL.Exec(regionMultiplePerMSQL)

			return err
		},
	}
}
