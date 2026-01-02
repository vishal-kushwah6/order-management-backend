package Cursor

import (
	"encoding/base64"
	"encoding/json"
	"time"
)

type ProductCursor struct {
	CreatedAt time.Time `json:"created_at"`
	ID        string    `json:"id"`
}

func EncodeCursor(c ProductCursor) string {
	b, _ := json.Marshal(c)
	return base64.StdEncoding.EncodeToString(b)
}

func DecodeCursor(s string) (*ProductCursor, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	var c ProductCursor
	err = json.Unmarshal(b, &c)
	return &c, err
}
