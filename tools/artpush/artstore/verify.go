package artstore

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/huykingsofm/project-b/tools/artpush/worldart"
	"github.com/huykingsofm/project-b/tools/objectstore"
)

// Verify reads the catalog at the URL as a client does, then asks for each picture that it names,
// and returns the number of pictures and an error that lists what is not as a client needs it: not
// found, not JSON or not an image, and, when an origin is given, with no header that lets that
// origin use it (the catalog is fetched and the pictures are textures of WebGL).
func Verify(catalogURL, origin string, client *http.Client) (int, error) {
	var catalog worldart.Catalog
	if problem := objectstore.ReadCatalog(catalogURL, origin, client, &catalog); problem != "" {
		return 0, fmt.Errorf("the catalog is not as the clients need it: %s", problem)
	}
	urls := make(map[string]string, len(catalog.Pictures))
	for id, picture := range catalog.Pictures {
		urls[id] = picture.URL
	}
	problems := objectstore.CheckEach(urls, origin, "image/", client)
	if len(problems) == 0 {
		return len(urls), nil
	}
	return len(urls), fmt.Errorf("%d of %d pictures are not as the clients need them:\n%s",
		len(problems), len(urls), strings.Join(problems, "\n"))
}
