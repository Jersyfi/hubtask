// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Jersyfi/hubtask/core/application/usecase"
)

// ciExportColumns is the objects' CSV shape, fixed as the entries' file is: an object type's
// attributes differ per type, so they travel as one JSON cell rather than as columns that come
// and go.
var ciExportColumns = []string{
	"id", "class", "name", "stage", "status", "owner_account_id", "owner_group_id", "location_id",
	"review_due", "quantity", "last_seen_at", "created_at", "updated_at", "version", "attributes",
}

// cisExportWriter writes a hub's objects in the format the body names (`x-hubtask-rest-writer`),
// chosen before the use case runs.
func (c *RestController) cisExportWriter(_ *http.Request, sent map[string]any) (outputWriter, error) {
	format, _ := sent["format"].(string)
	if format != "CSV" && format != "JSON" {
		return nil, exportFormatUnknown(format)
	}
	return func(w http.ResponseWriter, r *http.Request, out usecase.Output) {
		rows := exportRows(w, out)
		if format == "JSON" {
			writeJSON(w, r, http.StatusOK, out)
			return
		}
		writeCiCSV(w, r, rows)
	}, nil
}

func writeCiCSV(w http.ResponseWriter, r *http.Request, rows []usecase.Output) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="hubtask-objects.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	writer := csv.NewWriter(w)
	if err := writer.Write(ciExportColumns); err != nil {
		reportExportFailure(r, err)
		return
	}
	record := make([]string, len(ciExportColumns))
	for _, row := range rows {
		for i, column := range ciExportColumns {
			record[i] = ciCell(row[column])
		}
		if err := writer.Write(record); err != nil {
			reportExportFailure(r, err)
			return
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		reportExportFailure(r, err)
	}
}

// ciCell renders one cell; a text through spreadsheetText, so a name starting with "=" is no
// formula in somebody's spreadsheet. Times are UTC: an object has no reader's zone to keep.
func ciCell(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return spreadsheetText(v)
	case time.Time:
		return v.UTC().Format(time.RFC3339)
	case map[string]any:
		encoded, err := json.Marshal(v)
		if err != nil {
			return ""
		}
		return spreadsheetText(string(encoded))
	default:
		return fmt.Sprint(v)
	}
}
