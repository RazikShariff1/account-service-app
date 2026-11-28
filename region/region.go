// Package region stores one coverage polygon per masjid (m_id comes from
// the caller's token).
package region

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gofr.dev/pkg/gofr"
	gofrHTTP "gofr.dev/pkg/gofr/http"

	"main/middleware"
)

type Point struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type Region struct {
	MId       int     `json:"m_id"`
	Name      string  `json:"name"`
	Points    []Point `json:"points"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

func RegisterRoutes(a *gofr.App) {
	a.GET("/region", Get)
	a.PUT("/region", Upsert)
	a.DELETE("/region", Delete)
}

func validate(pts []Point) error {
	if len(pts) < 3 {
		return gofrHTTP.ErrorInvalidParam{Params: []string{"points"}}
	}

	for _, p := range pts {
		if p.Lat < -90 || p.Lat > 90 || p.Lng < -180 || p.Lng > 180 {
			return gofrHTTP.ErrorInvalidParam{Params: []string{"points"}}
		}
	}

	return nil
}

func Get(c *gofr.Context) (any, error) {
	claims, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return nil, gofrHTTP.ErrorInvalidParam{Params: []string{"token"}}
	}

	var (
		v   Region
		raw []byte
	)

	err := c.SQL.QueryRowContext(c,
		`SELECT m_id, name, points, created_at, updated_at FROM region WHERE m_id = $1`, claims.MId).
		Scan(&v.MId, &v.Name, &raw, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, gofrHTTP.ErrorEntityNotFound{Name: "m_id", Value: "region"}
		}

		return nil, err
	}

	v.Points = []Point{}
	_ = json.Unmarshal(raw, &v.Points)

	return v, nil
}

// Upsert creates or replaces the masjid's region.
func Upsert(c *gofr.Context) (any, error) {
	claims, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return nil, gofrHTTP.ErrorInvalidParam{Params: []string{"token"}}
	}

	var v Region
	if err := c.Bind(&v); err != nil {
		return nil, err
	}

	if err := validate(v.Points); err != nil {
		return nil, err
	}

	v.MId = claims.MId
	v.Name = strings.TrimSpace(v.Name)
	raw, _ := json.Marshal(v.Points)
	now := time.Now().UTC().Format(time.RFC3339)

	err := c.SQL.QueryRowContext(c,
		`INSERT INTO region (m_id, points, created_at, updated_at) VALUES ($1, $2, $3, $3)
		 ON CONFLICT (m_id) DO UPDATE SET points = EXCLUDED.points, updated_at = EXCLUDED.updated_at
		 RETURNING created_at, updated_at`,
		v.MId, v.Name, raw, now).Scan(&v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return v, nil
}

func Delete(c *gofr.Context) (any, error) {
	claims, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return nil, gofrHTTP.ErrorInvalidParam{Params: []string{"token"}}
	}

	result, err := c.SQL.ExecContext(c, `DELETE FROM region WHERE m_id = $1`, claims.MId)
	if err != nil {
		return nil, err
	}

	if n, err := result.RowsAffected(); err != nil {
		return nil, err
	} else if n == 0 {
		return nil, gofrHTTP.ErrorEntityNotFound{Name: "m_id", Value: "region"}
	}

	return "region successfully deleted", nil
}
