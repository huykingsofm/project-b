package objectstore

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
)

// ReadCatalog reads the catalog at the URL into the value, as a client does, and returns what is
// wrong with it, or nothing: not found, not JSON, or, when an origin is given, with no header that
// lets that origin fetch it.
func ReadCatalog(catalogURL, origin string, client *http.Client, into any) string {
	response, problem := ask(catalogURL, origin, client)
	if problem != "" {
		return problem
	}
	defer response.Body.Close()
	if problem := checkResponse(response, catalogURL, origin, "application/json"); problem != "" {
		return problem
	}
	if err := json.NewDecoder(response.Body).Decode(into); err != nil {
		return fmt.Sprintf("it is not a catalog: %v", err)
	}
	return ""
}

// CheckEach asks for each URL, by its name, a few at a time, and returns what is wrong with each
// one that is not as a client needs it, in order: not found, a content type that does not start
// with the kind, or, when an origin is given, with no header that lets that origin use it.
func CheckEach(urlsByName map[string]string, origin, kind string, client *http.Client) []string {
	var group sync.WaitGroup
	var lock sync.Mutex
	var problems []string
	jobs := make(chan string)
	for range min(workers, max(len(urlsByName), 1)) {
		group.Go(func() {
			for name := range jobs {
				if problem := checkOne(urlsByName[name], origin, kind, client); problem != "" {
					lock.Lock()
					problems = append(problems, name+": "+problem)
					lock.Unlock()
				}
			}
		})
	}
	for name := range urlsByName {
		jobs <- name
	}
	close(jobs)
	group.Wait()
	slices.Sort(problems)
	return problems
}

// checkOne is what is wrong with the object at the URL, or nothing.
func checkOne(target, origin, kind string, client *http.Client) string {
	response, problem := ask(target, origin, client)
	if problem != "" {
		return problem
	}
	defer response.Body.Close()
	return checkResponse(response, target, origin, kind)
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
