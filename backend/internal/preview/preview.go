package preview

// Version is the renderer's version. The image URL carries it, so a design change gets a new URL in every
// crawler cache.
const Version = 1

// Card is what a preview shows of a shared run. Host is the site's host the image names.
type Card struct {
	Name  string
	Score int
	Host  string
}
