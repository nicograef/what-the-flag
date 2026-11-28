package content

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io/fs"
	"regexp"
	"strconv"
	"strings"

	"github.com/nicograef/what-the-flag/internal/country"
)

const (
	// GeographyPath is the vendored Wikidata geography query result, CRLF as served.
	GeographyPath   = "data/sources/wikidata/geography.csv"
	geographyHeader = "iso2,property,item,labelEn,labelDe,elevation,country"
	entityPrefix    = "http://www.wikidata.org/entity/"
)

// The Wikidata properties the geography query reads.
const (
	PropHighestPoint = "P610"
	PropLowestPoint  = "P1589"
	PropDrivingSide  = "P1622"
)

// LeftHandTraffic is the Wikidata item a P1622 statement names for left-hand traffic.
const LeftHandTraffic = "Q11920728"

var (
	iso2Re = regexp.MustCompile(`^[A-Z]{2}$`)
	qidRe  = regexp.MustCompile(`^Q[1-9]\d*$`)
)

// GeographyRow is one truthy value of a geography property for one country.
type GeographyRow struct {
	Code     string
	Property string
	// Item is the value's QID; Label holds its de and en labels, empty where Wikidata has none.
	Item  string
	Label country.Names
	// Elevation is the item's best-rank elevation in metres as served, empty when it has none.
	Elevation string
	// Country is the QID of the country item.
	Country string
}

// ReadGeography reads the vendored geography CSV and rejects a wrong header, property, entity or elevation.
func ReadGeography(fsys fs.FS) ([]GeographyRow, error) {
	raw, err := fs.ReadFile(fsys, GeographyPath)
	if err != nil {
		return nil, err
	}
	r := csv.NewReader(bytes.NewReader(raw))
	r.FieldsPerRecord = strings.Count(geographyHeader, ",") + 1
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", GeographyPath, err)
	}
	if len(records) == 0 || strings.Join(records[0], ",") != geographyHeader {
		return nil, fmt.Errorf("%s: the header is not %q", GeographyPath, geographyHeader)
	}
	rows := make([]GeographyRow, 0, len(records)-1)
	for i, rec := range records[1:] {
		line := i + 2
		row := GeographyRow{
			Code: rec[0], Property: rec[1], Label: country.Names{En: rec[3], De: rec[4]}, Elevation: rec[5],
		}
		if !iso2Re.MatchString(row.Code) {
			return nil, fmt.Errorf("%s:%d: iso2 %q is not two capital letters", GeographyPath, line, row.Code)
		}
		switch row.Property {
		case PropHighestPoint, PropLowestPoint, PropDrivingSide:
		default:
			return nil, fmt.Errorf("%s:%d: property %q is none of %s, %s and %s",
				GeographyPath, line, row.Property, PropHighestPoint, PropLowestPoint, PropDrivingSide)
		}
		for _, e := range []struct {
			field, uri string
			qid        *string
		}{{"item", rec[2], &row.Item}, {"country", rec[6], &row.Country}} {
			qid, ok := strings.CutPrefix(e.uri, entityPrefix)
			if !ok || !qidRe.MatchString(qid) {
				return nil, fmt.Errorf("%s:%d: %s %q is no Wikidata item", GeographyPath, line, e.field, e.uri)
			}
			*e.qid = qid
		}
		if row.Elevation != "" {
			if _, err := strconv.ParseFloat(row.Elevation, 64); err != nil {
				return nil, fmt.Errorf("%s:%d: elevation %q is no number", GeographyPath, line, row.Elevation)
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}
