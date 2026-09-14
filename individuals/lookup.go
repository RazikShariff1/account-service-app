package individuals

import (
	"database/sql"
	"fmt"

	"gofr.dev/pkg/gofr"
	gofrSQL "gofr.dev/pkg/gofr/datasource/sql"

	"main/h"
	"main/m"
	"main/road"
)

type referenceRefs struct {
	Halqa  Halqa
	Masjid Masjid
	Road   Road
}

func resolveReferences(c *gofr.Context, hID, mID, rID int) (*referenceRefs, []string, error) {
	var hName, mName, rName sql.NullString

	err := c.SQL.QueryRowContext(c, `
SELECT (SELECT name FROM h WHERE id = $1), (SELECT name FROM m WHERE id = $2), (SELECT name FROM road WHERE id = $3)`,
		hID, mID, rID).Scan(&hName, &mName, &rName)
	if err != nil {
		return nil, nil, err
	}

	var missing []string

	if !hName.Valid {
		missing = append(missing, "h_id")
	}

	if !mName.Valid {
		missing = append(missing, "m_id")
	}

	if !rName.Valid {
		missing = append(missing, "r_id")
	}

	refs := &referenceRefs{
		Halqa:  Halqa{Id: hID, Name: hName.String},
		Masjid: Masjid{Id: mID, Name: mName.String},
		Road:   Road{Id: rID, Name: rName.String},
	}

	return refs, missing, nil
}

func withPrimaryTx(db querier, fn func(tx *gofrSQL.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

type querier interface {
	Begin() (*gofrSQL.Tx, error)
}

func enrichIndividual(c *gofr.Context, resp *IndividualResponse) error {
	refs, missing, err := resolveReferences(c, resp.Halqa.Id, resp.Masjid.Id, resp.Road.Id)
	if err != nil {
		return err
	}

	if len(missing) > 0 {
		return fmt.Errorf("individuals: reference(s) not found: %v", missing)
	}

	resp.Halqa = refs.Halqa
	resp.Masjid = refs.Masjid
	resp.Road = refs.Road

	return nil
}

func uniqueInts(ids []int) []int {
	seen := make(map[int]struct{}, len(ids))
	result := make([]int, 0, len(ids))

	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}

		seen[id] = struct{}{}

		result = append(result, id)
	}

	return result
}

func enrichIndividuals(c *gofr.Context, list []*IndividualResponse, includeHData bool) error {
	if len(list) == 0 {
		return nil
	}

	return withPrimaryTx(c.SQL, func(tx *gofrSQL.Tx) error {
		hIDs := make([]int, len(list))
		mIDs := make([]int, len(list))
		rIDs := make([]int, len(list))

		for i, ind := range list {
			hIDs[i] = ind.Halqa.Id
			mIDs[i] = ind.Masjid.Id
			rIDs[i] = ind.Road.Id
		}

		hs, err := h.GetByIDs(tx, uniqueInts(hIDs))
		if err != nil {
			return err
		}

		halqaByID := make(map[int]Halqa, len(hs))
		for _, v := range hs {
			halqaByID[v.Id] = Halqa{Id: v.Id, Name: v.Name}
		}

		ms, err := m.GetByIDs(tx, uniqueInts(mIDs))
		if err != nil {
			return err
		}

		var masjidHalqaNameByID map[int]string

		if includeHData {
			var masjidHIDs []int

			for _, v := range ms {
				if v.HId != 0 {
					masjidHIDs = append(masjidHIDs, v.HId)
				}
			}

			masjidHs, err := h.GetByIDs(tx, uniqueInts(masjidHIDs))
			if err != nil {
				return err
			}

			masjidHalqaNameByID = make(map[int]string, len(masjidHs))
			for _, v := range masjidHs {
				masjidHalqaNameByID[v.Id] = v.Name
			}
		}

		masjidByID := make(map[int]Masjid, len(ms))
		for _, v := range ms {
			masjid := Masjid{Id: v.Id, Name: v.Name}

			if includeHData && v.HId != 0 {
				hID := v.HId
				masjid.HId = &hID

				if name, ok := masjidHalqaNameByID[v.HId]; ok {
					masjid.HName = &name
				}
			}

			masjidByID[v.Id] = masjid
		}

		rs, err := road.GetByIDs(tx, uniqueInts(rIDs))
		if err != nil {
			return err
		}

		roadByID := make(map[int]Road, len(rs))
		for _, v := range rs {
			roadByID[v.Id] = Road{Id: v.Id, Name: v.Name}
		}

		for _, ind := range list {
			halqa, ok := halqaByID[ind.Halqa.Id]
			if !ok {
				return fmt.Errorf("individuals: h_id %d not found", ind.Halqa.Id)
			}

			ind.Halqa = halqa

			masjid, ok := masjidByID[ind.Masjid.Id]
			if !ok {
				return fmt.Errorf("individuals: m_id %d not found", ind.Masjid.Id)
			}

			ind.Masjid = masjid

			rd, ok := roadByID[ind.Road.Id]
			if !ok {
				return fmt.Errorf("individuals: r_id %d not found", ind.Road.Id)
			}

			ind.Road = rd
		}

		return nil
	})
}
