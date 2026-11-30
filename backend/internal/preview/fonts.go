package preview

import (
	_ "embed"
	"fmt"

	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
)

var (
	//go:embed fonts/Archivo-Bold.ttf
	boldTTF []byte
	//go:embed fonts/Archivo-ExtraBold.ttf
	extraBoldTTF []byte

	bold      = mustParse(boldTTF)
	extraBold = mustParse(extraBoldTTF)
)

// mustParse parses an embedded face; a face that fails to parse is a build defect.
func mustParse(ttf []byte) *opentype.Font {
	f, err := opentype.Parse(ttf)
	if err != nil {
		panic(fmt.Sprintf("preview: parse embedded font: %v", err))
	}
	return f
}

// covers reports whether both embedded faces hold a glyph for every rune of name.
func covers(name string) bool {
	var buf sfnt.Buffer
	for _, r := range name {
		for _, f := range []*opentype.Font{bold, extraBold} {
			if i, err := f.GlyphIndex(&buf, r); err != nil || i == 0 {
				return false
			}
		}
	}
	return true
}
