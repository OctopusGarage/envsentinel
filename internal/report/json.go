package report

import (
	"encoding/json"

	"github.com/OctopusGarage/envsentinel/internal/model"
)

// JSON renders the report as indented JSON with a trailing newline.
func JSON(rep model.Report) (string, error) {
	bytes, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes) + "\n", nil
}
