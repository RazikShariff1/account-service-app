// Package region stores coverage zones (polygons) for a masjid. A masjid can
// have many zones; m_id comes from the caller's token.
package region

import (
	"encoding/json"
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
	Id        int     `json:"id"`
	MId       int     `json:"m_id"`
	Name      string  `json:"name"`
	Points    []Point `json:"points"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

func RegisterRoutes(a *gofr.App) {
	a.POST("/region", Create)
	a.GET("/region", GetAll)
	a.GET("/region/{id}", Get)
	a.PUT("/region/{id}", Update)
	a.DELETE("/region/{id}", Delete)
}

func validate(v *Region) error {
	v.Name = strings.TrimSpace(v.Name)
	if v.Name == "" {
		return gofrHTTP.ErrorInvalidParam{Params: []string{"name"}}
	}

	if len(v.Points) < 3 {
		return gofrHTTP.ErrorInvalidParam{Params: []string{"points"}}
	}

	for _, p := range v.Points {
		if p.Lat < -90 || p.Lat > 90 || p.Lng < -180 || p.Lng > 180 {
			return gofrHTTP.ErrorInvalidParam{Params: []string{"points"}}
		}
	}

	return nil
}

func mID(c *gofr.Context) (int, error) {
	claims, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return 0, gofrHTTP.ErrorInvalidParam{Params: []string{"token"}}
	}

	return claims.MId, nil
}

type scanner interface{ Scan(dest ...any) error }

func scan(s scanner) (Region, error) {
	var (
		v   Region
		raw []byte
	)

	if err := s.Scan(&v.Id, &v.MId, &v.Name, &raw, &v.CreatedAt, &v.UpdatedAt); err != nil {
		return v, err
	}

	v.Points = []Point{}
	_ = json.Unmarshal(raw, &v.Points)

	return v, nil
}

const cols = `id, m_id, name, points, created_at, updated_at`

func Create(c *gofr.Context) (any, error) {
	m, err := mID(c)
	if err != nil {
		return nil, err
	}

	var v Region
	if err := c.Bind(&v); err != nil {
		return nil, err
	}

	if err := validate(&v); err != nil {
		return nil, err
	}

	raw, _ := json.Marshal(v.Points)
	now := time.Now().UTC().Format(time.RFC3339)

	return scan(c.SQL.QueryRowContext(c,
		`INSERT INTO region (m_id, name, points, created_at, updated_at) VALUES ($1, $2, $3, $4, $4)
		 RETURNING `+cols, m, v.Name, raw, now))
}

func GetAll(c *gofr.Context) (any, error) {
	m, err := mID(c)
	if err != nil {
		return nil, err
	}

	rows, err := c.SQL.QueryContext(c, `SELECT `+cols+` FROM region WHERE m_id = $1 ORDER BY id`, m)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Region{}

	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}

		out = append(out, v)
	}

	return out, rows.Err()
}

func Get(c *gofr.Context) (any, error) {
	m, err := mID(c)
	if err != nil {
		return nil, err
	}

	id := c.PathParam("id")

	v, err := scan(c.SQL.QueryRowContext(c, `SELECT `+cols+` FROM region WHERE id = $1 AND m_id = $2`, id, m))
	if err != nil {
		return nil, gofrHTTP.ErrorEntityNotFound{Name: "id", Value: id}
	}

	return v, nil
}

func Update(c *gofr.Context) (any, error) {
	m, err := mID(c)
	if err != nil {
		return nil, err
	}

	id := c.PathParam("id")

	var v Region
	if err := c.Bind(&v); err != nil {
		return nil, err
	}

	if err := validate(&v); err != nil {
		return nil, err
	}

	raw, _ := json.Marshal(v.Points)
	now := time.Now().UTC().Format(time.RFC3339)

	res, err := scan(c.SQL.QueryRowContext(c,
		`UPDATE region SET name = $1, points = $2, updated_at = $3 WHERE id = $4 AND m_id = $5
		 RETURNING `+cols, v.Name, raw, now, id, m))
	if err != nil {
		return nil, gofrHTTP.ErrorEntityNotFound{Name: "id", Value: id}
	}

	return res, nil
}

func Delete(c *gofr.Context) (any, error) {
	m, err := mID(c)
	if err != nil {
		return nil, err
	}

	id := c.PathParam("id")

	result, err := c.SQL.ExecContext(c, `DELETE FROM region WHERE id = $1 AND m_id = $2`, id, m)
	if err != nil {
		return nil, err
	}

	if n, err := result.RowsAffected(); err != nil {
		return nil, err
	} else if n == 0 {
		return nil, gofrHTTP.ErrorEntityNotFound{Name: "id", Value: id}
	}

	return "region successfully deleted", nil
}
