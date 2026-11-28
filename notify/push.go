// Package notify triggers push notifications through communication-svc as a
// side effect of other packages' own operations (e.g. an account or
// individual being created), without making those operations depend on
// communication-svc being up.
package notify

import (
	"encoding/json"
	"strings"

	"gofr.dev/pkg/gofr"

	"main/middleware"
)

type pushRequest struct {
	MId          int            `json:"m_id"`
	TemplateName string         `json:"template_name"`
	TemplateData map[string]any `json:"template_data"`
	ImageURL     string         `json:"image,omitempty"`
}

// ToMasjid sends a push notification, via communication-svc, to every
// account under mID. It's best-effort: any failure is logged and swallowed
// rather than returned, so a communication-svc outage can never fail the
// caller's own request.
func ToMasjid(c *gofr.Context, mID int, templateName string, templateData map[string]any) {
	ToMasjidWithImage(c, mID, templateName, templateData, "")
}

// ToMasjidWithImage is ToMasjid plus an optional image shown in the
// notification. imageURL must be a publicly reachable https URL; empty
// means no image. sent as the "image" field, which communication-svc maps to the FCM image.
func ToMasjidWithImage(c *gofr.Context, mID int, templateName string, templateData map[string]any, imageURL string) {
	body, err := json.Marshal(pushRequest{MId: mID, TemplateName: templateName, TemplateData: templateData, ImageURL: imageURL})
	if err != nil {
		c.Logger.Errorf("notify: failed to marshal push request for template %q: %v", templateName, err)
		return
	}

	headers := map[string]string{"Authorization": middleware.AuthHeaderFromContext(c)}

	resp, err := c.GetHTTPService("communication-svc").PostWithHeaders(c, "push/send", nil, body, headers)
	if err != nil {
		c.Logger.Errorf("notify: communication-svc push/send failed for template %q: %v", templateName, err)
		return
	}

	defer resp.Body.Close()
}

// PushImageURL turns a Cloudinary delivery URL into one suited to push
// notifications (max 1024px wide, auto quality, JPEG so iOS can render it).
// Non-Cloudinary or empty URLs are returned unchanged.
func PushImageURL(u string) string {
	const marker = "res.cloudinary.com/"

	if !strings.Contains(u, marker) || !strings.Contains(u, "/image/upload/") {
		return u
	}

	return strings.Replace(u, "/image/upload/", "/image/upload/w_1024,c_limit,q_auto,f_jpg/", 1)
}
