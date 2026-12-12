// Package worldart reads the art of a world (the art file, the art of each map and the art of each
// type of static entity), checks it, and makes of it the catalog: everything that the client draws,
// each picture by an ID whose first parts are its kind (plan/en/art-storage.md).
package worldart

import (
	"errors"
	"fmt"
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
	"github.com/huykingsofm/project-b/tools/worldpush/worldmap"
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
var pictureBranches = []string{"ui/", MonsterBranch, "effect/"}

// MinimapID is the ID of the picture of the whole map of the zone with the number, counted from 1.
func MinimapID(zoneNumber int) string { return MinimapBranch + "zone-" + strconv.Itoa(zoneNumber) }

// FormAtlasID is the ID of the atlas of the form with the name.
func FormAtlasID(formName string) string { return MonsterBranch + formName }

// Art is the art of a world, read and checked.
type Art struct {
	world   *worldfile.File
	file    ArtFile
	sources []medium.Source
	// manifests are the manifests of the outfits of the looks
	manifests map[outfitKey]manifest
	// worldMap is the world map of the world, nil for a world with none
	worldMap *worldmap.WorldMap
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
	looks := append(slices.Clone(a.file.Looks), townsfolkAsLooks(a.file.TownsfolkLooks)...)
	manifests, err := readManifests(world.Directory(), looks)
	if err != nil {
		return nil, err
	}
	a.manifests = manifests
	if a.worldMap, err = worldmap.Load(world); err != nil {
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
func (art *Art) Sources() []medium.Source { return slices.Clone(art.sources) }

// Medium is the art as a medium of tools/worldpush: no picture is deleted, as a client of
// `main` may still ask for one that the catalog no longer names, and every picture is fetched
// by the page, as a texture of WebGL.
func (art *Art) Medium() medium.Medium {
	return medium.Of(medium.Row[Catalog]{
		Folder: ImagesFolder, Sources: art.Sources(), Catalog: art.Catalog,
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
func (art *Art) Catalog(urlOf func(medium.Source) string) Catalog {
	catalog := Catalog{
		Pictures: map[string]CatalogPicture{}, Forms: map[string]string{},
		Types: map[string]CatalogType{}, Zones: map[string]CatalogZone{},
		Items: art.catalogItems(), Skills: art.catalogSkills(), Looks: art.catalogLooks(),
		TownsfolkLooks: art.catalogTownsfolkLooks(), StartZones: art.startZones(),
	}
	urlByID := map[string]string{}
	for _, source := range art.sources {
		urlByID[source.ID] = urlOf(source)
	}
	for _, t := range art.file.Tilesets {
		catalog.Pictures[TilesetBranch+t.ID] = CatalogPicture{
			URL: urlByID[TilesetBranch+t.ID], TileSize: t.TileSize, Columns: t.Columns,
			Padding: t.Padding,
		}
	}
	for _, s := range art.file.Sprites {
		catalog.Pictures[SpriteBranch+s.ID] = CatalogPicture{
			URL: urlByID[SpriteBranch+s.ID], AnchorX: s.AnchorX, AnchorY: s.AnchorY,
		}
	}
	for _, p := range art.file.Pictures {
		catalog.Pictures[p.ID] = CatalogPicture{
			URL: urlByID[p.ID], Atlas: p.Atlas, Frames: p.Frames,
		}
	}
	for _, source := range slices.Concat(
		actorSources(art.world.Directory(), art.file.Looks, art.manifests),
		townsfolkSources(art.world.Directory(), art.file.TownsfolkLooks, art.manifests),
	) {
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
	for _, t := range art.world.StaticTypes() {
		footX, footY := t.FootPoint()
		catalogType := CatalogType{Name: t.Name, Ground: t.Ground, FootX: footX, FootY: footY}
		if t.Art != "" {
			catalogType.Sprite = SpriteBranch + t.Art
		}
		catalog.Types[strconv.Itoa(int(t.ID))] = catalogType
	}
	for number := 1; number <= len(art.world.Zones); number++ {
		zone := art.catalogZone(number)
		if zone.Minimap != "" {
			catalog.Pictures[zone.Minimap] = CatalogPicture{URL: urlByID[zone.Minimap]}
		}
		catalog.Zones[strconv.Itoa(number)] = zone
	}
	catalog.WorldMap = art.worldMap
	return catalog
}

func (a *Art) catalogZone(number int) CatalogZone {
	zone := CatalogZone{Layers: []CatalogLayer{}, Pictures: []string{}}
	spriteOf := map[string]string{}
	for _, t := range a.world.StaticTypes() {
		if t.Art != "" {
			spriteOf[t.Name] = SpriteBranch + t.Art
		}
	}
	for _, name := range a.world.PlacedTypes(number) {
		if sprite, ok := spriteOf[name]; ok {
			zone.Pictures = append(zone.Pictures, sprite)
		}
	}
	art := a.world.MapArt(number)
	if art != nil {
		for _, layer := range art.Layers {
			zone.Layers = append(zone.Layers, CatalogLayer{
				Name: layer.Name, Tileset: TilesetBranch + layer.Tileset, Cells: layer.Cells,
			})
			zone.Pictures = append(zone.Pictures, TilesetBranch+layer.Tileset)
		}
		if art.Minimap != "" {
			zone.Minimap = MinimapID(number)
		}
	}
	zone.Pictures = append(zone.Pictures, a.townsfolkPicturesIn(number)...)
	slices.Sort(zone.Pictures)
	zone.Pictures = slices.Compact(zone.Pictures)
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
	sources = append(sources, actorSources(a.world.Directory(), a.file.Looks, a.manifests)...)
	sources = append(sources, townsfolkSources(
		a.world.Directory(), a.file.TownsfolkLooks, a.manifests,
	)...)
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
	problems = append(problems, a.checkLooks(seen)...)
	return append(problems, a.checkTownsfolkLooks(seen)...)
}

// catalogItems is the pictures of each kind of item of the art file, by its ItemID.
func (art *Art) catalogItems() map[string]ItemArt {
	items := map[string]ItemArt{}
	for _, item := range art.file.Items {
		if itemID, known := action.ItemIDByName(item.Name); known {
			items[strconv.Itoa(int(itemID))] = item
		}
	}
	return items
}

// catalogSkills is the icon of each skill of the art file, by its SkillID.
func (art *Art) catalogSkills() map[string]SkillArt {
	skills := map[string]SkillArt{}
	for _, skill := range art.file.Skills {
		if skillID, known := action.SkillIDByName(skill.Name); known {
			skills[strconv.Itoa(int(skillID))] = skill
		}
	}
	return skills
}

// checkItems is what is wrong with the pictures of the items: a name that is no item or is named
// twice, an icon or a picture on the ground that is none, and, in a world with an art file, an
// item with no pictures.
func (art *Art) checkItems(seen map[string]bool) []string {
	var problems []string
	named := map[string]bool{}
	for _, item := range art.file.Items {
		if _, known := action.ItemIDByName(item.Name); !known || named[item.Name] {
			problems = append(problems, fmt.Sprintf(
				"the item %q of the art is no item or is named twice", item.Name,
			))
		}
		named[item.Name] = true
		for _, id := range []string{item.Icon, item.Ground} {
			if !seen[id] {
				problems = append(problems, fmt.Sprintf(
					"the item %q has the picture %q, which is none", item.Name, id,
				))
			}
		}
	}
	if art.world.Art == "" {
		return problems
	}
	for _, name := range action.ItemNames() {
		if !named[name] {
			problems = append(problems, fmt.Sprintf("the item %q has no pictures", name))
		}
	}
	return problems
}

// checkSkills is what is wrong with the icons of the skills: a name that is no skill or is named
// twice, or an icon that is none. A skill may have no icon.
func (art *Art) checkSkills(seen map[string]bool) []string {
	var problems []string
	named := map[string]bool{}
	for _, skill := range art.file.Skills {
		if _, known := action.SkillIDByName(skill.Name); !known || named[skill.Name] {
			problems = append(problems, fmt.Sprintf(
				"the skill %q of the art is no skill or is named twice", skill.Name,
			))
		}
		named[skill.Name] = true
		if !seen[skill.Icon] {
			problems = append(problems, fmt.Sprintf(
				"the skill %q has the icon %q, which is none", skill.Name, skill.Icon,
			))
		}
	}
	return problems
}

// catalogLooks is the pictures of each look of the art file, by its number from 1 in the looks of
// the configuration.
func (art *Art) catalogLooks() map[string]CatalogLook {
	names := art.lookNames()
	looks := map[string]CatalogLook{}
	for _, look := range art.file.Looks {
		if index := slices.Index(names, look.Name); index >= 0 {
			looks[strconv.Itoa(index+1)] = catalogLook(look, art.manifests)
		}
	}
	return looks
}

// checkLooks is what is wrong with the pictures of the looks: a name that is no look or is named
// twice, a portrait that is none, a manifest that does not hold together (actor.go), and, in a
// world with an art file, a look with no pictures.
func (art *Art) checkLooks(seen map[string]bool) []string {
	var problems []string
	names := art.lookNames()
	named := map[string]bool{}
	for _, look := range art.file.Looks {
		if !slices.Contains(names, look.Name) || named[look.Name] {
			problems = append(problems, fmt.Sprintf(
				"the look %q of the art is no look or is named twice", look.Name,
			))
		}
		named[look.Name] = true
		if !seen[look.Portrait] {
			problems = append(problems, fmt.Sprintf(
				"the look %q has the portrait %q, which is none", look.Name, look.Portrait,
			))
		}
		problems = append(problems, checkOutfits(look)...)
		for _, outfit := range look.Outfits {
			problems = append(problems, checkActor(
				art.world.Directory(), art.file.Items, look, outfit,
				art.manifests[outfitKey{look.Name, outfit.FromMajorRealm}], seen)...)
		}
	}
	if art.world.Art == "" {
		return problems
	}
	for _, name := range names {
		if !named[name] {
			problems = append(problems, fmt.Sprintf("the look %q has no pictures", name))
		}
	}
	return problems
}

// lookNames are the names of the looks of the configuration of the world, in the order of their
// numbers, or none when the configuration does not hold together (the world reports it).
func (art *Art) lookNames() []string {
	store, err := config.NewStore(art.world.ConfigDocument())
	if err != nil {
		return nil
	}
	return action.PlayerLookNames(store.Snapshot())
}

// startZones are the numbers of the zones that a new character starts in, by the configuration of
// the world, or none when the configuration does not hold together (the world reports it).
func (art *Art) startZones() []int {
	store, err := config.NewStore(art.world.ConfigDocument())
	if err != nil {
		return []int{}
	}
	return action.PlayerStartZones(store.Snapshot())
}

// checkPicture is what is wrong with a picture of the list of the art file: an ID under no branch,
// or an atlas that does not cut it into cells.
func checkPicture(picture Picture) []string {
	var problems []string
	if !slices.ContainsFunc(pictureBranches, func(branch string) bool {
		return strings.HasPrefix(picture.ID, branch)
	}) {
		problems = append(problems, fmt.Sprintf(
			"the picture %q is under none of the branches %s", picture.ID,
			strings.Join(pictureBranches, ", "),
		))
	}
	for index, frame := range picture.Frames {
		if frame[0] < 0 || frame[1] < 0 || frame[2] < 1 || frame[3] < 1 {
			problems = append(problems, fmt.Sprintf(
				"the frame %d of the sheet %q is %d by %d pixels at (%d, %d)", index, picture.ID,
				frame[2], frame[3], frame[0], frame[1],
			))
		}
	}
	if picture.Atlas == nil {
		return problems
	}
	if picture.Atlas.Cell < 1 || picture.Atlas.Columns < 1 {
		problems = append(problems, fmt.Sprintf(
			"the atlas %q has cells of %d pixels and %d columns", picture.ID, picture.Atlas.Cell,
			picture.Atlas.Columns,
		))
	}
	if picture.Atlas.Facings < 0 || picture.Atlas.Scale < 0 {
		problems = append(problems, fmt.Sprintf(
			"the atlas %q has %d facings and a scale of %v", picture.ID, picture.Atlas.Facings,
			picture.Atlas.Scale,
		))
	}
	for name, clip := range picture.Atlas.Clips {
		if clip.FramesPerSecond < 0 {
			problems = append(problems, fmt.Sprintf(
				"the clip %q of the atlas %q plays at %v frames a second", name, picture.ID,
				clip.FramesPerSecond,
			))
		}
		if clip.Column < 0 || clip.Frames < 1 || clip.Column+clip.Frames > picture.Atlas.Columns {
			problems = append(problems, fmt.Sprintf(
				"the clip %q of the atlas %q has %d frames from the column %d, outside its %d "+
					"columns", name, picture.ID, clip.Frames, clip.Column, picture.Atlas.Columns,
			))
		}
	}
	slices.Sort(problems) // the clips are a map: their order is not the same each time
	return problems
}

// checkOutfits is what is wrong with the outfits of a look: none, the first not from major realm 0,
// or the realms that do not go up.
func checkOutfits(look LookArt) []string {
	var problems []string
	if len(look.Outfits) == 0 || look.Outfits[0].FromMajorRealm != 0 {
		problems = append(problems, fmt.Sprintf(
			"the look %q has no outfit from major realm 0", look.Name,
		))
	}
	for index := 1; index < len(look.Outfits); index++ {
		if look.Outfits[index].FromMajorRealm <= look.Outfits[index-1].FromMajorRealm {
			problems = append(problems, fmt.Sprintf(
				"the outfits of the look %q do not go up in major realm", look.Name,
			))
			break
		}
	}
	return problems
}
