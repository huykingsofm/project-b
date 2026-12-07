package worldart

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
)

// ActorBranch is the branch of the catalog of the pictures of the people: one atlas for each look,
// tier and heading, as `actor/<look>/<tier>/<heading>`. A client loads them when it needs them,
// never all at once (plan/en/human-sprites.md).
const ActorBranch = "actor/"

// ActorTiers are the tiers of a look in order: one for each major realm of the server from 0.
var ActorTiers = []string{"pham-nhan", "luyen-khi", "truc-co", "kim-dan", "nguyen-anh", "hoa-than"}

// ActorHeadings are the headings of an atlas in the order of the facings of the server, from 0:
// east first, clockwise.
var ActorHeadings = []string{
	"east", "ese", "southeast", "sse", "south", "ssw", "southwest", "wsw",
	"west", "wnw", "northwest", "nnw", "north", "nne", "northeast", "ene",
}

// The clips that every atlas has, and the layers that a sword is drawn on, with the number that a
// socket of the catalog tells each by: 0 over the body, 1 under it.
var (
	requiredClips = []string{
		"walk", "run", "attack", "hurt", "corpse", "stand", "armedStand", "charge",
	}
	knownEnds = []string{"", "stand", "armedStand", "hold"}
)

var swordLayers = map[string]float64{"inFrontOfBody": 0, "behindBody": 1}

// ActorAtlasID is the ID of the picture of the atlas of the look, tier and heading.
func ActorAtlasID(lookName, tier, heading string) string {
	return ActorBranch + lookName + "/" + tier + "/" + heading
}

// manifest is the file that the designer hands over with the atlases of a look.
type manifest struct {
	Cell         [2]int                              `json:"cell"`
	Anchor       [2]int                              `json:"anchor"`
	DisplayScale float64                             `json:"displayScale"`
	Weapon       manifestWeapon                      `json:"weapon"`
	Realms       map[string]map[string]manifestAtlas `json:"realms"`
}

type manifestWeapon struct {
	ID            string   `json:"id"`
	SourceGrip    [2]int   `json:"sourceGrip"`
	UniformScale  float64  `json:"uniformScale"`
	FrontHandMask handMask `json:"frontHandMask"`
	AttachedClips []string `json:"attachedClips"`
}

type handMask struct {
	Radius  float64 `json:"radius"`
	Feather float64 `json:"feather"`
}

type manifestAtlas struct {
	Atlas string               `json:"atlas"`
	Clips map[string]ActorClip `json:"clips"`
}

// CatalogLook is how a look is drawn: its portraits (one for each tier), the cell of its atlases
// and the foot in it, the scale that a cell is drawn at, its sword, and its atlases for each tier
// and each heading in the order of ActorTiers and ActorHeadings.
type CatalogLook struct {
	Name      string                `json:"name"`
	Portraits []string              `json:"portraits"`
	Cell      int                   `json:"cell"`
	Anchor    [2]int                `json:"anchor"`
	Scale     float64               `json:"scale"`
	Weapon    CatalogWeapon         `json:"weapon"`
	Tiers     [][]CatalogActorAtlas `json:"tiers"`
}

// CatalogWeapon is the sword that is drawn over the body: the name of its item (a person wears it
// when its gear cell is this item's), the point of its picture that a hand holds, the scale of its
// picture, and the circle where the front hand is drawn over it again.
type CatalogWeapon struct {
	Item         string  `json:"item"`
	SourceGrip   [2]int  `json:"sourceGrip"`
	UniformScale float64 `json:"uniformScale"`
	MaskRadius   float64 `json:"maskRadius"`
	MaskFeather  float64 `json:"maskFeather"`
}

// CatalogActorAtlas is the ID of one atlas and how each clip of it is played.
type CatalogActorAtlas struct {
	Picture string               `json:"picture"`
	Clips   map[string]ActorClip `json:"clips"`
}

// ActorClip is a clip of an atlas: its frames are in the row from the column, each shown for its
// time. A clip with a loop plays again; one without stays on the frame HoldFrame when its End is
// `hold`, else it goes to the pose that End names. ImpactMs is when a blow lands; Stride the
// distance in units that one turn of its frames covers; Sockets, when the sword is drawn, one
// for each frame: the grip x and y in the cell, the rotation in degrees, and 1 when it is flipped.
type ActorClip struct {
	Row         int          `json:"row"`
	Column      int          `json:"column"`
	Frames      int          `json:"frames"`
	DurationsMs []int        `json:"durationsMs"`
	Loop        bool         `json:"loop,omitempty"`
	End         string       `json:"end,omitempty"`
	HoldFrame   int          `json:"holdFrame,omitempty"`
	ImpactMs    int          `json:"impactMs,omitempty"`
	Stride      float64      `json:"stride,omitempty"`
	Sockets     [][5]float64 `json:"sockets,omitempty"`
}

// UnmarshalJSON reads a clip with its sockets folded into the four numbers of each.
func (c *ActorClip) UnmarshalJSON(data []byte) error {
	type plain ActorClip
	var raw struct {
		plain
		WeaponSockets []struct {
			Grip        [2]float64 `json:"grip"`
			RotationDeg float64    `json:"rotationDeg"`
			FlipX       bool       `json:"flipX"`
			Layer       string     `json:"layer"`
		} `json:"weaponSockets"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*c = ActorClip(raw.plain)
	for _, socket := range raw.WeaponSockets {
		layer, known := swordLayers[socket.Layer]
		if !known {
			return fmt.Errorf("a socket is on the layer %q, want inFrontOfBody or behindBody",
				socket.Layer)
		}
		flip := 0.0
		if socket.FlipX {
			flip = 1
		}
		c.Sockets = append(c.Sockets, [5]float64{
			socket.Grip[0], socket.Grip[1], socket.RotationDeg, flip, layer,
		})
	}
	return nil
}

// loadManifests reads the manifest of each look of the art file.
func (a *Art) loadManifests() error {
	a.manifests = map[string]manifest{}
	for _, look := range a.file.Looks {
		var m manifest
		data, err := os.ReadFile(filepath.Join(a.world.Directory(), look.Manifest))
		if err == nil {
			err = json.Unmarshal(data, &m)
		}
		if err != nil {
			return fmt.Errorf("the manifest of the look %q: %w", look.Name, err)
		}
		a.manifests[look.Name] = m
	}
	return nil
}

// atlasFile is the path of an atlas, counted from the cwd of the world.
func atlasFile(look LookArt, atlas manifestAtlas) string {
	return path.Join(path.Dir(filepath.ToSlash(look.Manifest)), atlas.Atlas)
}

func (a *Art) catalogLook(look LookArt) CatalogLook {
	m := a.manifests[look.Name]
	catalogLook := CatalogLook{
		Name: look.Name, Portraits: look.Portraits, Cell: m.Cell[0], Anchor: m.Anchor,
		Scale: m.DisplayScale,
		Weapon: CatalogWeapon{
			Item: m.Weapon.ID, SourceGrip: m.Weapon.SourceGrip,
			UniformScale: m.Weapon.UniformScale, MaskRadius: m.Weapon.FrontHandMask.Radius,
			MaskFeather: m.Weapon.FrontHandMask.Feather,
		},
	}
	for _, tier := range ActorTiers {
		var atlases []CatalogActorAtlas
		for _, heading := range ActorHeadings {
			atlases = append(atlases, CatalogActorAtlas{
				Picture: ActorAtlasID(look.Name, tier, heading),
				Clips:   m.Realms[tier][heading].Clips,
			})
		}
		catalogLook.Tiers = append(catalogLook.Tiers, atlases)
	}
	return catalogLook
}

// checkActor is what is wrong with the manifest of a look: a cell, a foot or a sword that makes no
// sense, a tier or a heading with no atlas, an atlas that is not a WebP file, a clip that is
// missing or does not lie in its image, a time that is not told for each frame, and a sword with
// no socket for a frame, or with an item that has no cell of the gear.
func (a *Art) checkActor(look LookArt, seen map[string]bool) []string {
	m := a.manifests[look.Name]
	who := fmt.Sprintf("the manifest of the look %q", look.Name)
	var problems []string
	if m.Cell[0] < 1 || m.Cell[0] != m.Cell[1] || m.DisplayScale <= 0 ||
		m.Weapon.UniformScale <= 0 {
		problems = append(problems, fmt.Sprintf("%s has the cell %v and the scale %v, the sword "+
			"the scale %v", who, m.Cell, m.DisplayScale, m.Weapon.UniformScale))
	}
	if m.Anchor[0] < 0 || m.Anchor[1] < 0 || m.Anchor[0] >= m.Cell[0] || m.Anchor[1] >= m.Cell[1] {
		problems = append(problems,
			fmt.Sprintf("%s has the foot %v outside its cell", who, m.Anchor))
	}
	if !a.itemHasGear(m.Weapon.ID) {
		problems = append(problems, fmt.Sprintf(
			"%s has the sword %q, which is no item of the art with a cell of the gear", who,
			m.Weapon.ID,
		))
	}
	for tier := range m.Realms {
		if !slices.Contains(ActorTiers, tier) {
			problems = append(problems, fmt.Sprintf("%s has the tier %q, which is none", who, tier))
		}
	}
	for _, tier := range ActorTiers {
		for heading := range m.Realms[tier] {
			if !slices.Contains(ActorHeadings, heading) {
				problems = append(problems, fmt.Sprintf(
					"%s has the heading %q in the tier %q, which is none", who, heading, tier,
				))
			}
		}
		for _, heading := range ActorHeadings {
			atlas, ok := m.Realms[tier][heading]
			if !ok || !seen[ActorAtlasID(look.Name, tier, heading)] {
				problems = append(problems,
					fmt.Sprintf("%s has no atlas for %s/%s", who, tier, heading))
				continue
			}
			problems = append(problems,
				a.checkAtlas(look, m, tier+"/"+heading, atlas)...)
		}
	}
	return problems
}

func (a *Art) itemHasGear(name string) bool {
	return slices.ContainsFunc(a.file.Items, func(item ItemArt) bool {
		_, known := action.ItemIDByName(item.Name)
		return known && item.Name == name && item.GearCell != nil
	})
}

func (a *Art) checkAtlas(look LookArt, m manifest, where string, atlas manifestAtlas) []string {
	who := fmt.Sprintf("the atlas %s of the look %q", where, look.Name)
	var problems []string
	width, height, err := webpSize(filepath.Join(a.world.Directory(), atlasFile(look, atlas)))
	if err != nil {
		return []string{who + ": " + err.Error()}
	}
	cell := m.Cell[0]
	for _, name := range requiredClips {
		if _, ok := atlas.Clips[name]; !ok {
			problems = append(problems, fmt.Sprintf("%s has no clip %q", who, name))
		}
	}
	for name, clip := range atlas.Clips {
		problems = append(problems, checkClip(who, name, clip, cell, width, height)...)
		attached := slices.Contains(m.Weapon.AttachedClips, name)
		if attached && len(clip.Sockets) != clip.Frames {
			problems = append(problems, fmt.Sprintf(
				"%s: the clip %q has %d sockets for %d frames", who, name, len(clip.Sockets),
				clip.Frames,
			))
		}
	}
	for _, name := range m.Weapon.AttachedClips {
		if _, ok := atlas.Clips[name]; !ok {
			problems = append(problems, fmt.Sprintf(
				"%s has no clip %q, which the sword is drawn on", who, name,
			))
		}
	}
	slices.Sort(problems) // the clips are a map: their order is not the same each time
	return problems
}

func checkClip(who, name string, clip ActorClip, cell, width, height int) []string {
	var problems []string
	if clip.Row < 0 || clip.Column < 0 || clip.Frames < 1 ||
		(clip.Column+clip.Frames)*cell > width || (clip.Row+1)*cell > height {
		problems = append(problems, fmt.Sprintf(
			"%s: the clip %q has %d frames from the column %d of the row %d, outside the image of "+
				"%d by %d pixels", who, name, clip.Frames, clip.Column, clip.Row, width, height,
		))
	}
	if len(clip.DurationsMs) != clip.Frames {
		problems = append(problems, fmt.Sprintf(
			"%s: the clip %q has %d frames and %d times", who, name, clip.Frames,
			len(clip.DurationsMs),
		))
	}
	for _, duration := range clip.DurationsMs {
		if duration < 1 {
			problems = append(problems,
				fmt.Sprintf("%s: the clip %q has a time of %d", who, name, duration))
		}
	}
	if !slices.Contains(knownEnds, clip.End) {
		problems = append(problems,
			fmt.Sprintf("%s: the clip %q ends with %q", who, name, clip.End))
	}
	if clip.HoldFrame < 0 || clip.HoldFrame >= max(clip.Frames, 1) {
		problems = append(problems, fmt.Sprintf(
			"%s: the clip %q holds the frame %d of %d", who, name, clip.HoldFrame, clip.Frames,
		))
	}
	return problems
}

// webpSize is the width and the height in pixels of a WebP file, from its header: the three forms
// of the format (lossy, lossless, extended) put them in three places.
func webpSize(file string) (int, int, error) {
	f, err := os.Open(file)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	head := make([]byte, 30)
	if _, err := io.ReadFull(f, head); err != nil {
		return 0, 0, fmt.Errorf("%s is not a WebP file: %w", file, err)
	}
	if string(head[0:4]) != "RIFF" || string(head[8:12]) != "WEBP" {
		return 0, 0, fmt.Errorf("%s is not a WebP file", file)
	}
	switch string(head[12:16]) {
	case "VP8X":
		return 1 + (int(head[24]) | int(head[25])<<8 | int(head[26])<<16),
			1 + (int(head[27]) | int(head[28])<<8 | int(head[29])<<16), nil
	case "VP8L":
		bits := binary.LittleEndian.Uint32(head[21:25])
		return 1 + int(bits&0x3fff), 1 + int(bits>>14&0x3fff), nil
	case "VP8 ":
		return int(binary.LittleEndian.Uint16(head[26:28]) & 0x3fff),
			int(binary.LittleEndian.Uint16(head[28:30]) & 0x3fff), nil
	}
	return 0, 0, fmt.Errorf("%s is not a WebP file of a known form", file)
}

// actorSources is the atlas of each tier and heading of each look, for the list of sources.
func (a *Art) actorSources() []medium.Source {
	var sources []medium.Source
	for _, look := range a.file.Looks {
		for _, tier := range ActorTiers {
			for _, heading := range ActorHeadings {
				atlas, ok := a.manifests[look.Name].Realms[tier][heading]
				if !ok {
					continue
				}
				file := atlasFile(look, atlas)
				sources = append(sources, medium.Source{
					ID: ActorAtlasID(look.Name, tier, heading), Path: file,
					File: filepath.Join(a.world.Directory(), file),
				})
			}
		}
	}
	return sources
}
