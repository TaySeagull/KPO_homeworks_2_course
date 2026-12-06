package client

import (
	"encoding/json"
	"io"
)

// Helper function to decode JSON from an io.Reader into the target structure
func decodeJSON(reader io.Reader, target any) error {
	return json.NewDecoder(reader).Decode(target)
}
