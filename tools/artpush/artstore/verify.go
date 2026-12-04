package artstore

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/huykingsofm/project-b/tools/artpush/worldart"
)

// Verify reads the catalog at the URL as a client does, then asks for each picture that it names,
// and returns the number of pictures and an error that lists what is not as a client needs it: not
// found, not JSON or not an image, and, when an origin is given, with no header that lets that
// origin use it (the catalog is fetched and the pictures are textures of WebGL).
func Verify(catalogURL, origin string, client *http.Client) (int, error) {
	catalog, problem := readCatalog(catalogURL, origin, client)
	if problem != "" {
		return 0, fmt.Errorf("the catalog is not as the clients need it: %s", problem)
	}
	var group sync.WaitGroup
	var lock sync.Mutex
	var problems []string
	jobs := make(chan string)
	for range min(workers, max(len(catalog.Pictures), 1)) {
		group.Go(func() {
			for id := range jobs {
				problem := checkPicture(id, catalog.Pictures[id].URL, origin, client)
				if problem != "" {
					lock.Lock()
					problems = append(problems, problem)
					lock.Unlock()
				}
			}
		})
	}
	for id := range catalog.Pictures {
		jobs <- id
	}
	close(jobs)
	group.Wait()
	slices.Sort(problems)
	if len(problems) == 0 {
		return len(catalog.Pictures), nil
	}
	return len(catalog.Pictures), fmt.Errorf(
		"%d of %d pictures are not as the clients need them:\n%s",
		len(problems), len(catalog.Pictures), strings.Join(problems, "\n"),
	)
}

// readCatalog is the catalog at the URL, or what is wrong with it.
func readCatalog(
	catalogURL, origin string, client *http.Client,
) (worldart.Catalog, string) {
	var catalog worldart.Catalog
	response, problem := ask(catalogURL, origin, client)
	if problem != "" {
		return catalog, problem
	}
	defer response.Body.Close()
	if problem := checkResponse(response, catalogURL, origin, "application/json"); problem != "" {
		return catalog, problem
	}
	if err := json.NewDecoder(response.Body).Decode(&catalog); err != nil {
		return catalog, fmt.Sprintf("it is not a catalog: %v", err)
	}
	return catalog, ""
}

// checkPicture is what is wrong with the picture with the ID at the URL, or nothing.
func checkPicture(id, pictureURL, origin string, client *http.Client) string {
	response, problem := ask(pictureURL, origin, client)
	if problem != "" {
		return id + ": " + problem
	}
	defer response.Body.Close()
	if problem := checkResponse(response, pictureURL, origin, "image/"); problem != "" {
		return id + ": " + problem
	}
	return ""
}

// ask gets the URL with the origin of the page, when there is one.
func ask(target, origin string, client *http.Client) (*http.Response, string) {
	request, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return nil, err.Error()
	}
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err.Error()
	}
	return response, ""
}

// checkResponse is what is wrong with an answer: its status, a content type that does not start
// with the kind, or a header that does not let the origin use it.
func checkResponse(response *http.Response, target, origin, kind string) string {
	contentType := response.Header.Get("Content-Type")
	allowed := response.Header.Get("Access-Control-Allow-Origin")
	switch {
	case response.StatusCode != http.StatusOK:
		return fmt.Sprintf("status %d at %s", response.StatusCode, target)
	case !strings.HasPrefix(contentType, kind):
		return fmt.Sprintf("content type %q, not %s", contentType, kind)
	case origin != "" && allowed != "*" && allowed != origin:
		return fmt.Sprintf("the origin %s is not allowed (Access-Control-Allow-Origin %q)",
			origin, allowed)
	}
	return ""
}
