# Love Notes API Documentation

## Overview

The Love Notes API provides endpoints for creating, designing, minting, and viewing gift cards. The system uses a barcode-based workflow where each gift card is associated with a unique barcode.

## Base URL

- Development: `http://localhost:8080`
- Production: `https://api.love-notes.app`

## Authentication

Most endpoints are public for the MVP. Admin endpoints require JWT authentication.

```http
Authorization: Bearer <jwt_token>
```

## API Endpoints

### Health Check

#### GET /health
Returns the health status of the API.

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2023-11-20T10:00:00Z",
  "version": "1.0.0"
}
```

---

## Barcode Management

### Validate Barcode

#### GET /api/barcode/validate/:code
Validates a barcode and returns its current status.

**Parameters:**
- `code` (path) - The barcode to validate

**Response:**
```json
{
  "valid": true,
  "minted": false,
  "message": "Barcode is valid and ready for design"
}
```

### Mark Barcode as Used

#### POST /api/barcode/mark-used/:code
Marks a barcode as used when design process starts.

**Parameters:**
- `code` (path) - The barcode to mark as used

**Response:**
```json
{
  "message": "Barcode marked as used"
}
```

### Generate Barcode (Admin)

#### POST /api/barcode/generate
Generates a new barcode.

**Response:**
```json
{
  "barcode": {
    "id": "uuid",
    "code": "ABC-DEF-GHI-JKL",
    "is_used": false,
    "is_minted": false,
    "created_at": "2023-11-20T10:00:00Z",
    "expires_at": "2024-11-20T10:00:00Z"
  }
}
```

---

## Design Management

### Create Design

#### POST /api/design
Creates a new design for a barcode.

**Request Body:**
```json
{
  "barcode_id": "ABC-DEF-GHI-JKL"
}
```

**Response:**
```json
{
  "design": {
    "id": "design-uuid",
    "barcode_id": "ABC-DEF-GHI-JKL",
    "elements": [],
    "background": {
      "type": "color",
      "value": "#ffffff"
    },
    "dimensions": {
      "width": 400,
      "height": 600
    },
    "metadata": {
      "version": 1,
      "minted": false
    },
    "created_at": "2023-11-20T10:00:00Z",
    "updated_at": "2023-11-20T10:00:00Z"
  },
  "design_id": "design-uuid"
}
```

### Get Design

#### GET /api/design/:id
Retrieves a design by ID or barcode ID.

**Parameters:**
- `id` (path) - Design ID or barcode ID

**Response:**
```json
{
  "design": {
    "id": "design-uuid",
    "barcode_id": "ABC-DEF-GHI-JKL",
    "elements": [
      {
        "id": "element-uuid",
        "type": "text",
        "position": {"x": 50, "y": 50},
        "size": {"width": 200, "height": 30},
        "style": {
          "fontSize": 20,
          "fontFamily": "Inter",
          "fill": "#000000"
        },
        "content": {
          "text": "Hello World"
        },
        "visible": true
      }
    ],
    "background": {
      "type": "color",
      "value": "#ffffff"
    },
    "dimensions": {
      "width": 400,
      "height": 600
    }
  }
}
```

### Update Design

#### PUT /api/design/:id
Updates a design with new elements, background, or dimensions.

**Request Body:**
```json
{
  "elements": [
    {
      "id": "element-uuid",
      "type": "text",
      "position": {"x": 50, "y": 50},
      "size": {"width": 200, "height": 30},
      "style": {
        "fontSize": 20,
        "fontFamily": "Inter",
        "fill": "#000000"
      },
      "content": {
        "text": "Updated Text"
      },
      "visible": true
    }
  ],
  "background": {
    "type": "color",
    "value": "#f0f0f0"
  }
}
```

### Delete Design

#### DELETE /api/design/:id
Deletes a design (only if not minted).

**Response:**
```json
{
  "message": "Design deleted successfully"
}
```

---

## Media Management

### Upload Media

#### POST /api/media/upload
Uploads an image file for use in designs.

**Request:**
- Content-Type: `multipart/form-data`
- Form field: `file` (image file)
- Optional form field: `design_id` (string)

**Response:**
```json
{
  "media_id": "media-uuid",
  "url": "https://storage.googleapis.com/bucket/path/to/image.jpg",
  "file_name": "image.jpg",
  "size": 1024000,
  "message": "File uploaded successfully"
}
```

### Get Media

#### GET /api/media/:id
Retrieves media information by ID.

**Response:**
```json
{
  "media": {
    "id": "media-uuid",
    "original_name": "my-image.jpg",
    "file_name": "image.jpg",
    "content_type": "image/jpeg",
    "size": 1024000,
    "url": "https://storage.googleapis.com/bucket/path/to/image.jpg",
    "created_at": "2023-11-20T10:00:00Z",
    "expires_at": "2023-12-25T10:00:00Z"
  }
}
```

### Delete Media

#### DELETE /api/media/:id
Deletes a media file.

**Response:**
```json
{
  "message": "Media deleted successfully"
}
```

---

## Card Minting

### Mint Card

#### POST /api/mint/:designId
Mints a final card from a design.

**Parameters:**
- `designId` (path) - The design ID to mint

**Response:**
```json
{
  "card_id": "card-uuid",
  "preview_url": "https://storage.googleapis.com/bucket/cards/preview.png",
  "barcode_id": "ABC-DEF-GHI-JKL",
  "expires_at": "2023-12-20T10:00:00Z",
  "message": "Card minted successfully"
}
```

### Get Preview

#### GET /api/mint/preview/:designId
Generates a preview of the design before minting.

**Response:**
```json
{
  "design_id": "design-uuid",
  "preview_url": "https://storage.googleapis.com/bucket/temp/preview.png",
  "dimensions": {
    "width": 400,
    "height": 600
  },
  "elements": 3,
  "created_at": "2023-11-20T10:00:00Z",
  "updated_at": "2023-11-20T10:00:00Z"
}
```

---

## Card Viewing

### Get Card

#### GET /api/card/:barcode
Retrieves a minted card by barcode for viewing.

**Parameters:**
- `barcode` (path) - The barcode of the card

**Response:**
```json
{
  "card": {
    "id": "card-uuid",
    "barcode_id": "ABC-DEF-GHI-JKL",
    "preview_url": "https://storage.googleapis.com/bucket/cards/preview.png",
    "dimensions": {
      "width": 400,
      "height": 600
    },
    "download_count": 0,
    "max_downloads": 1,
    "created_at": "2023-11-20T10:00:00Z",
    "expires_at": "2023-12-20T10:00:00Z"
  }
}
```

### Download Card

#### POST /api/card/:barcode/download
Generates a download URL for the card and tracks the download.

**Parameters:**
- `barcode` (path) - The barcode of the card

**Response:**
```json
{
  "download_url": "https://storage.googleapis.com/bucket/cards/signed-url",
  "remaining_count": 0
}
```

### Get Download Status

#### GET /api/card/:barcode/download-status
Checks the download status of a card.

**Response:**
```json
{
  "card_id": "card-uuid",
  "download_count": 1,
  "max_downloads": 1,
  "remaining_count": 0,
  "can_download": false,
  "expires_at": "2023-12-20T10:00:00Z",
  "is_expired": false,
  "created_at": "2023-11-20T10:00:00Z",
  "download_history": [
    {
      "downloaded_at": "2023-11-20T10:30:00Z",
      "ip_address": "192.168.1.1"
    }
  ]
}
```

---

## Admin Endpoints

All admin endpoints require JWT authentication.

### Get System Stats

#### GET /api/admin/stats
Returns system statistics.

**Response:**
```json
{
  "stats": {
    "total_barcodes": 1000,
    "used_barcodes": 150,
    "minted_cards": 120,
    "total_downloads": 95,
    "active_cards": 115,
    "expired_cards": 5,
    "total_media_files": 300,
    "storage_used": 52428800
  }
}
```

### Trigger Cleanup

#### POST /api/admin/cleanup
Manually triggers the cleanup process.

**Response:**
```json
{
  "message": "Cleanup started"
}
```

---

## Error Responses

All endpoints return appropriate HTTP status codes and error messages:

### 400 Bad Request
```json
{
  "error": "Invalid request data"
}
```

### 401 Unauthorized
```json
{
  "error": "Authorization header required"
}
```

### 404 Not Found
```json
{
  "error": "Resource not found"
}
```

### 500 Internal Server Error
```json
{
  "error": "Internal server error"
}
```

---

## Rate Limiting

API endpoints are rate-limited to prevent abuse:
- Public endpoints: 100 requests per minute per IP
- Admin endpoints: 1000 requests per minute per authenticated user

Rate limit headers are included in responses:
```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1634567890
```

---

## CORS

The API supports CORS for web applications. In development, all origins are allowed. In production, only specified domains are permitted.

---

## Webhooks (Future)

Future versions may include webhook support for real-time notifications of card events:
- Card minted
- Card downloaded
- Card expired

---

## SDKs

Official SDKs will be available for:
- JavaScript/TypeScript
- Python
- Go
- PHP

---

## Support

For API support and questions:
- Email: api-support@love-notes.app
- Documentation: https://docs.love-notes.app
- GitHub Issues: https://github.com/love-notes/api/issues



