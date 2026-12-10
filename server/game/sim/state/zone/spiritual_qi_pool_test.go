package zone_test

import (
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state/zone"
)

func TestAZoneMakesQiUpToItsCapacityAndNotMore(t *testing.T) {
	zoneState := newState(t).WithSpiritualQi(10_000, 25_000)
	zoneState.MakeSpiritualQi(1_000)
	if got := zoneState.SpiritualQiHeld(); got != 10_000 {
		t.Fatalf("the zone holds %d after a second, want 10000", got)
	}
	zoneState.MakeSpiritualQi(500)
	zoneState.MakeSpiritualQi(5_000)
	if got := zoneState.SpiritualQiHeld(); got != 25_000 {
		t.Fatalf("the zone holds %d past its capacity, want 25000", got)
	}
}

func TestAZoneGivesWhatWasAskedWhenItHoldsAllOfItAndAPartByTheDemandWhenItDoesNot(t *testing.T) {
	first, second, third := sim.StateID(31), sim.StateID(32), sim.StateID(33)
	for _, test := range []struct {
		name    string
		held    uint32
		demands [3]uint64
		want    []zone.SpiritualQiGrant
		left    uint32
	}{
		{"enough", 10_000, [3]uint64{2_500, 2_500, 5_000}, []zone.SpiritualQiGrant{
			{ZoneLayerID: first, Amount: 2_500}, {ZoneLayerID: second, Amount: 2_500},
			{ZoneLayerID: third, Amount: 5_000},
		}, 0},
		{"short", 10_000, [3]uint64{10_000, 10_000, 20_000}, []zone.SpiritualQiGrant{
			{ZoneLayerID: first, Amount: 2_500}, {ZoneLayerID: second, Amount: 2_500},
			{ZoneLayerID: third, Amount: 5_000},
		}, 0},
		{"more than asked is kept", 10_000, [3]uint64{1_000, 0, 0}, []zone.SpiritualQiGrant{
			{ZoneLayerID: first, Amount: 1_000},
		}, 9_000},
	} {
		t.Run(test.name, func(t *testing.T) {
			// the pool is filled by making a second of a rate that holds exactly `held`
			zoneState := newState(t).WithSpiritualQi(test.held, 1_000_000)
			zoneState.MakeSpiritualQi(1_000)
			// the demands are told in the reverse order of the IDs: the grants come in ID order
			zoneState.RecordSpiritualQiDemand(third, test.demands[2])
			zoneState.RecordSpiritualQiDemand(second, test.demands[1])
			zoneState.RecordSpiritualQiDemand(first, test.demands[0])
			if got := zoneState.ShareSpiritualQi(); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("the grants are %+v, want %+v", got, test.want)
			}
			if got := zoneState.SpiritualQiHeld(); got != test.left {
				t.Fatalf("the zone holds %d, want %d", got, test.left)
			}
			if got := zoneState.ShareSpiritualQi(); len(got) != 0 {
				t.Fatalf("a second share gave %+v, want nothing: the demands are forgotten", got)
			}
		})
	}
}
