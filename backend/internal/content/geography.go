package content

import (
	"fmt"
	"io/fs"
	"regexp"
	"strconv"

	"github.com/nicograef/what-the-flag/internal/country"
)

const (
	// geographyPath is the vendored Wikidata geography query result, CRLF as served.
	geographyPath   = "data/sources/wikidata/geography.csv"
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

// WikidataSource is the source citing a Wikidata page; page is a QID, optionally with a "#" anchor.
func WikidataSource(page string) country.Source {
	return country.Source{Name: "Wikidata", URL: "https://www.wikidata.org/wiki/" + page}
}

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
	records, err := ReadCSV(fsys, geographyPath, geographyHeader)
	if err != nil {
		return nil, err
	}
	rows := make([]GeographyRow, len(records))
	for i, rec := range records {
		line := i + 2
		row := GeographyRow{
			Code: rec[0], Property: rec[1], Label: country.Names{En: rec[3], De: rec[4]}, Elevation: rec[5],
		}
		if row.Item, err = EntityRow(geographyPath, i, row.Code, "item", rec[2]); err != nil {
			return nil, err
		}
		if row.Country, err = EntityRow(geographyPath, i, row.Code, "country", rec[6]); err != nil {
			return nil, err
		}
		switch row.Property {
		case PropHighestPoint, PropLowestPoint, PropDrivingSide:
		default:
			return nil, fmt.Errorf("%s:%d: property %q is none of %s, %s and %s",
				geographyPath, line, row.Property, PropHighestPoint, PropLowestPoint, PropDrivingSide)
		}
		if row.Elevation != "" {
			if _, err := strconv.ParseFloat(row.Elevation, 64); err != nil {
				return nil, fmt.Errorf("%s:%d: elevation %q is no number", geographyPath, line, row.Elevation)
			}
		}
		rows[i] = row
	}
	return rows, nil
}
