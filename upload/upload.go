// Package upload issues signed Cloudinary upload parameters so the app can
// upload images straight to Cloudinary without the bytes passing through
// this service, and without the API secret leaving it.
package upload

import (
	"crypto/sha1" //nolint:gosec // Cloudinary's signature scheme mandates SHA-1
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"gofr.dev/pkg/gofr"
	gofrHTTP "gofr.dev/pkg/gofr/http"

	"main/middleware"
)

type SignatureResponse struct {
	CloudName string `json:"cloud_name"`
	APIKey    string `json:"api_key"`
	Timestamp int64  `json:"timestamp"`
	Folder    string `json:"folder"`
	Signature string `json:"signature"`
	UploadURL string `json:"upload_url"`
}

func RegisterRoutes(a *gofr.App) {
	a.POST("/upload-signature", Signature)
}

// sign follows Cloudinary's scheme: sort params alphabetically, join as
// k=v with &, append the API secret, SHA-1, hex.
func sign(folder string, ts int64, secret string) string {
	sum := sha1.Sum([]byte(fmt.Sprintf("folder=%s&timestamp=%d%s", folder, ts, secret))) //nolint:gosec

	return hex.EncodeToString(sum[:])
}

// Signature returns what the app needs to POST an image to
// upload_url as multipart form fields: file, api_key, timestamp, folder,
// signature. Images land in a per-masjid folder.
func Signature(c *gofr.Context) (any, error) {
	claims, ok := middleware.ClaimsFromContext(c)
	if !ok {
		return nil, gofrHTTP.ErrorInvalidParam{Params: []string{"token"}}
	}

	cloud := os.Getenv("CLOUDINARY_CLOUD_NAME")
	key := os.Getenv("CLOUDINARY_API_KEY")
	secret := os.Getenv("CLOUDINARY_API_SECRET")

	if cloud == "" || key == "" || secret == "" {
		c.Logger.Errorf("upload: CLOUDINARY_* env vars not configured")

		return nil, errors.New("image upload is not configured")
	}

	ts := time.Now().Unix()
	folder := "masjid_" + strconv.Itoa(claims.MId)

	return SignatureResponse{
		CloudName: cloud,
		APIKey:    key,
		Timestamp: ts,
		Folder:    folder,
		Signature: sign(folder, ts, secret),
		UploadURL: fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/image/upload", cloud),
	}, nil
}
