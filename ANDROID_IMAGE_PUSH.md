# Android app: image upload + image in push notifications

Backend is done (account-service-app + communication-svc). The app needs three things.

## 1. Get a signed upload (backend)
`POST /upload-signature` (Bearer token required, no body). Response:

```json
{ "cloud_name": "...", "api_key": "...", "timestamp": 1730000000,
  "folder": "masjid_12", "signature": "...", "upload_url": "https://api.cloudinary.com/v1_1/<cloud>/image/upload" }
```

## 2. Upload the image to Cloudinary
Resize first (max ~1024px, JPEG/quality ~80). Then multipart `POST` to `upload_url` with form fields:
`file`, `api_key`, `timestamp`, `folder`, `signature` (use the values exactly as returned; do not add other signed params).

The response contains `secure_url`. Save it as `img` on the individual:
`POST /individuals` / `PUT /individuals/{id}` with `"img": "<secure_url>"`.

Signatures are time-limited (~1h): request a fresh one per upload.

## 3. Show the image in the notification
When a new individual is added, the backend sends a push with `image` set to a resized
Cloudinary URL (max 1024px wide, JPEG).
- If the FCM message is a `notification` message, Android displays `notification.image` automatically when the app is in the background.
- For foreground / data handling, in `FirebaseMessagingService.onMessageReceived`: download the image URL (off the main thread, with a short timeout) and show it with `NotificationCompat.BigPictureStyle().bigPicture(bitmap)`. If the download fails, show the plain text notification.

## Backend config still needed
Set `CLOUDINARY_CLOUD_NAME`, `CLOUDINARY_API_KEY`, `CLOUDINARY_API_SECRET` in `configs/.env` and on Render.

## Not covered
New-account pushes have no image (accounts have no image field).
