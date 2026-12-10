// Package worldart reads the art of a world (the art file, the art of each map and the art of each
// type of static entity), checks it, and makes of it the catalog: everything that the client draws,
// each picture by an ID whose first parts are its kind (plan/en/art-storage.md).
package worldart

import (
	"errors"
	"fmt"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/huykingsofm/project-b/server/game/worldfile"
)

// The branches of the catalog that the art file does not write: each tileset, sprite and minimap
// is told under one of them, and the atlas of a species under MonsterBranch.
const (
	TilesetBranch = "ground/tileset/"
	SpriteBranch  = "ground/sprite/"
	MinimapBranch = "minimap/"
	MonsterBranch = "character/monster/"
)

// ImagesFolder is the folder of the bucket that the pictures are in.
const ImagesFolder = "images/"

// pictureBranches are the branches that a picture of the list of the art file may be under.
var pictureBranches = []string{"ui/", "character/human/", MonsterBranch, "effect/"}

// MinimapID is the ID of the picture of the whole map of the zone with the number, counted from 1.
func MinimapID(zoneNumber int) string { return MinimapBranch + "zone-" + strconv.Itoa(zoneNumber) }

// FormAtlasID is the ID of the atlas of the form with the name.
func FormAtlasID(formName string) string { return MonsterBranch + formName }

// Art is the art of a world, read and checked.
type Art struct {
	world   *worldfile.File
	file    ArtFile
	sources []medium.Source
	// manifests are the manifests of the looks, by the name of the look (actor.go)
	manifests map[string]manifest
}

// Load reads the art of the world and checks it: every picture is a file, no ID is used twice, a
// picture of the list is under one of the branches and an atlas cuts it into cells, a type and a
// layer name a sprite and a tileset that are there, and every species has an atlas. A world with
// no art file has no picture, and is not asked for the atlas of a species.
func Load(world *worldfile.File) (*Art, error) {
	a := &Art{world: world}
	if world.Art != "" {
		if err := world.ReadJSON(world.Art, "the file of the art", &a.file); err != nil {
			return nil, err
		}
	}
	if err := a.loadManifests(); err != nil {
		return nil, err
	}
	a.sources = a.collectSources()
	if problems := a.check(); len(problems) > 0 {
		return nil, errors.New("the art of the world does not hold together: " +
			strings.Join(problems, "; "))
	}
	return a, nil
}

// Sources are the pictures of the catalog, by their IDs in order.
func (a *Art) Sources() []medium.Source { return slices.Clone(a.sources) }

// Medium is the art as a medium of tools/worldpush: no picture is deleted, as a client of
// `main` may still ask for one that the catalog no longer names, and every picture is fetched
// by the page, as a texture of WebGL.
func (a *Art) Medium() medium.Medium {
	return medium.Of(medium.Row[Catalog]{
		Folder: ImagesFolder, Sources: a.Sources(), Catalog: a.Catalog,
		Fetches: func(catalog Catalog) []medium.Fetch {
			var fetches []medium.Fetch
			for id, picture := range catalog.Pictures {
				fetches = append(fetches,
					medium.Fetch{Name: id, URL: picture.URL, Kind: "image/", ByPage: true})
			}
			return fetches
		},
	})
}

// Catalog is the catalog of the art, with the URL of each picture that urlOf gives for its source.
func (a *Art) Catalog(urlOf func(medium.Source) string) Catalog {
	catalog := Catalog{
		Pictures: map[string]CatalogPicture{}, Forms: map[string]string{},
		Types: map[string]CatalogType{}, Zones: map[string]CatalogZone{},
		Items: a.catalogItems(), Skills: a.catalogSkills(), Looks: a.catalogLooks(),
	}
	urlByID := map[string]string{}
	for _, source := range a.sources {
		urlByID[source.ID] = urlOf(source)
	}
	for _, t := range a.file.Tilesets {
		catalog.Pictures[TilesetBranch+t.ID] = CatalogPicture{
			URL: urlByID[TilesetBranch+t.ID], TileSize: t.TileSize, Columns: t.Columns,
			Padding: t.Padding,
		}
	}
	for _, s := range a.file.Sprites {
		catalog.Pictures[SpriteBranch+s.ID] = CatalogPicture{
			URL: urlByID[SpriteBranch+s.ID], AnchorX: s.AnchorX, AnchorY: s.AnchorY,
		}
	}
	for _, p := range a.file.Pictures {
		catalog.Pictures[p.ID] = CatalogPicture{
			URL: urlByID[p.ID], Atlas: p.Atlas, Frames: p.Frames,
		}
	}
	for _, source := range a.actorSources() {
		catalog.Pictures[source.ID] = CatalogPicture{URL: urlByID[source.ID]}
	}
	for _, name := range worldfile.SpeciesNames() {
		species, _ := worldfile.SpeciesNumber(name)
		for form, formName := range worldfile.FormNames(species) {
			if _, ok := catalog.Pictures[FormAtlasID(formName)]; !ok {
				continue
			}
			number := worldfile.FormNumber(species, state.FormID(form))
			catalog.Forms[strconv.Itoa(int(number))] = FormAtlasID(formName)
		}
	}
	for _, t := range a.world.StaticTypes() {
		footX, footY := t.FootPoint()
		catalogType := CatalogType{Name: t.Name, Ground: t.Ground, FootX: footX, FootY: footY}
		if t.Art != "" {
			catalogType.Sprite = SpriteBranch + t.Art
		}
		catalog.Types[strconv.Itoa(int(t.ID))] = catalogType
	}
	for number := 1; number <= len(a.world.Zones); number++ {
		zone := a.catalogZone(number)
		if zone.Minimap != "" {
			catalog.Pictures[zone.Minimap] = CatalogPicture{URL: urlByID[zone.Minimap]}
		}
		catalog.Zones[strconv.Itoa(number)] = zone
	}
	return catalog
}

func (a *Art) catalogZone(number int) CatalogZone {
	zone := CatalogZone{Layers: []CatalogLayer{}}
	art := a.world.MapArt(number)
	if art == nil {
		return zone
	}
	for _, layer := range art.Layers {
		zone.Layers = append(zone.Layers, CatalogLayer{
			Name: layer.Name, Tileset: TilesetBranch + layer.Tileset, Cells: layer.Cells,
		})
	}
	if art.Minimap != "" {
		zone.Minimap = MinimapID(number)
	}
	return zone
}

// collectSources is every picture that the art, the maps and the types name, with its ID.
func (a *Art) collectSources() []medium.Source {
	var sources []medium.Source
	add := func(id, picturePath string) {
		sources = append(sources, medium.Source{
			ID: id, Path: filepath.ToSlash(picturePath),
			File: filepath.Join(a.world.Directory(), picturePath),
		})
	}
	for _, t := range a.file.Tilesets {
		add(TilesetBranch+t.ID, t.Image)
	}
	for _, s := range a.file.Sprites {
		add(SpriteBranch+s.ID, s.Image)
	}
	for _, p := range a.file.Pictures {
		add(p.ID, p.Image)
	}
	sources = append(sources, a.actorSources()...)
	for number := 1; number <= len(a.world.Zones); number++ {
		if art := a.world.MapArt(number); art != nil && art.Minimap != "" {
			add(MinimapID(number), art.Minimap)
		}
	}
	slices.SortStableFunc(sources, func(x, y medium.Source) int {
		return strings.Compare(x.ID, y.ID)
	})
	return sources
}

// check is what is wrong with the art.
func (a *Art) check() []string {
	var problems []string
	seen := map[string]bool{}
	for _, source := range a.sources {
		if strings.HasSuffix(source.ID, "/") || seen[source.ID] {
			problems = append(problems, fmt.Sprintf("the picture %q has an ID that is used or "+
				"empty", source.ID))
		}
		seen[source.ID] = true
		if _, err := os.Stat(source.File); err != nil {
			problems = append(problems, fmt.Sprintf("the picture %q: %v", source.ID, err))
		}
	}
	for _, t := range a.file.Tilesets {
		if t.TileSize < 1 || t.Columns < 1 || t.Padding < 0 {
			problems = append(problems, fmt.Sprintf(
				"the tileset %q has a tile of %d units, %d columns and a padding of %d",
				t.ID, t.TileSize, t.Columns, t.Padding,
			))
		}
	}
	for _, p := range a.file.Pictures {
		problems = append(problems, checkPicture(p)...)
	}
	for _, t := range a.world.StaticTypes() {
		if t.Art != "" && !seen[SpriteBranch+t.Art] {
			problems = append(problems, fmt.Sprintf(
				"the type %q has the sprite %q, which is none", t.Name, t.Art,
			))
		}
	}
	for number := 1; number <= len(a.world.Zones); number++ {
		art := a.world.MapArt(number)
		if art == nil {
			continue
		}
		for _, layer := range art.Layers {
			if !seen[TilesetBranch+layer.Tileset] {
				problems = append(problems, fmt.Sprintf(
					"the layer %q of the map of the zone %d has the tileset %q, which is none",
					layer.Name, number, layer.Tileset,
				))
			}
		}
	}
	if a.world.Art != "" {
		for _, name := range worldfile.SpeciesNames() {
			species, _ := worldfile.SpeciesNumber(name)
			for _, formName := range worldfile.FormNames(species) {
				if !seen[FormAtlasID(formName)] {
					problems = append(problems, fmt.Sprintf(
						"the form %q of the species %q has no atlas %q",
						formName, name, FormAtlasID(formName),
					))
				}
			}
		}
	}
	problems = append(problems, a.checkItems(seen)...)
	problems = append(problems, a.checkSkills(seen)...)
	return append(problems, a.checkLooks(seen)...)
}

// checkPicture is what is wrong with a picture of the list of the art file: an ID under no branch,
// or an atlas that does not cut it into cells.
func checkPicture(p Picture) []string {
	var problems []string
	if !slices.ContainsFunc(pictureBranches, func(branch string) bool {
		return strings.HasPrefix(p.ID, branch)
	}) {
		problems = append(problems, fmt.Sprintf(
			"the picture %q is under none of the branches %s", p.ID,
			strings.Join(pictureBranches, ", "),
		))
	}
	for index, frame := range p.Frames {
		if frame[0] < 0 || frame[1] < 0 || frame[2] < 1 || frame[3] < 1 {
			problems = append(problems, fmt.Sprintf(
				"the frame %d of the sheet %q is %d by %d pixels at (%d, %d)", index, p.ID,
				frame[2], frame[3], frame[0], frame[1],
			))
		}
	}
	if p.Atlas == nil {
		return problems
	}
	if p.Atlas.Cell < 1 || p.Atlas.Columns < 1 {
		problems = append(problems, fmt.Sprintf(
			"the atlas %q has cells of %d pixels and %d columns", p.ID, p.Atlas.Cell,
			p.Atlas.Columns,
		))
	}
	if p.Atlas.Facings < 0 || p.Atlas.Scale < 0 {
		problems = append(problems, fmt.Sprintf(
			"the atlas %q has %d facings and a scale of %v", p.ID, p.Atlas.Facings, p.Atlas.Scale,
		))
	}
	for name, clip := range p.Atlas.Clips {
		if clip.Column < 0 || clip.Frames < 1 || clip.Column+clip.Frames > p.Atlas.Columns {
			problems = append(problems, fmt.Sprintf(
				"the clip %q of the atlas %q has %d frames from the column %d, outside its %d "+
					"columns", name, p.ID, clip.Frames, clip.Column, p.Atlas.Columns,
			))
		}
	}
	slices.Sort(problems) // the clips are a map: their order is not the same each time
	return problems
}
