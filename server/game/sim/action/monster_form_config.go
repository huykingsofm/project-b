package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// monsterFormVars are the variables of the configuration that make a monster in one form of its
// species, all beginning with the prefix of the form (`monster.pig.piglet`): its stats
// (`<prefix>.stats.*`), its progress, the names of its skills, how long its corpse lies, and its
// auto mode (`<prefix>.auto.*`): the ranges in units (and the chance of a walk about in percent
// and how far it goes at most, in units), from the place where it is made (the patrol
// range and the activity range) or from where it is (the chase range), the reaction in ticks of
// the zone, whom it goes after (as state.AutoTargetKinds), and what it does when it is hit
// (state.HitReactionKind, and for a flight how long it lasts and how many percent faster it runs).
type monsterFormVars struct {
	stats    characterStatsVars
	progress characterProgressVars
	skills   config.Var[[]string]

	corpseMilliseconds config.Var[int]
	patrolRange        config.Var[int]
	patrolMovePercent  config.Var[int]
	patrolMaxDistance  config.Var[int]
	activityRange      config.Var[int]
	engageRange        config.Var[int]
	chaseRange         config.Var[int]
	reactionTicks      config.Var[int]
	targetKindsBitmask config.Var[int]
	hitReaction        config.Var[int]
	alarmMilliseconds  config.Var[int]
	runWhen            config.Var[int]
	threatRange        config.Var[int]
	fleeMinDistance    config.Var[int]
}

// newMonsterFormVars declares the variables of a form of a monster, whose names begin with the
// prefix.
func newMonsterFormVars(prefix string) monsterFormVars {
	rangeInUnits := func(name string) config.Var[int] {
		return config.NewVar[int](prefix+".auto."+name, config.Range(0, 32000))
	}
	return monsterFormVars{
		stats:    newCharacterStatsVars(prefix + ".stats"),
		progress: newCharacterProgressVars(prefix + ".progress"),
		skills:   config.NewVar[[]string](prefix + ".skills"),

		corpseMilliseconds: config.NewVar[int](prefix+".corpse_ms", config.Range(0, 600_000)),
		patrolRange:        rangeInUnits("patrol_range"),
		patrolMovePercent: config.NewVar[int](
			prefix+".auto.patrol_move_percent", config.Range(0, 100),
		),
		patrolMaxDistance: rangeInUnits("patrol_max_distance"),
		activityRange:     rangeInUnits("activity_range"),
		engageRange:       rangeInUnits("engage_range"),
		chaseRange:        rangeInUnits("chase_range"),
		reactionTicks: config.NewVar[int](
			prefix+".auto.reaction_ticks", config.Range(1, 100_000),
		),
		targetKindsBitmask: config.NewVar[int](
			prefix+".auto.target_kinds_bitmask", config.Range(0, 7),
		),
		hitReaction: config.NewVar[int](
			prefix+".auto.hit_reaction", config.Range(0, int(state.HitReactionFlee)),
		),
		alarmMilliseconds: config.NewVar[int](
			prefix+".auto.alarm_milliseconds", config.Range(0, 600_000),
		),
		runWhen: config.NewVar[int](
			prefix+".auto.run_when", config.Range(0, int(state.RunThreatened)),
		),
		threatRange:     rangeInUnits("threat_range"),
		fleeMinDistance: rangeInUnits("flee_min_distance"),
	}
}

// templateOfSpecies is templateOf for a monster of the species, as the function that a
// formDefinition holds.
func (vars monsterFormVars) templateOfSpecies(
	species state.Species,
) func(config.ReadOnlySnapshot, uint32) state.CharacterTemplate {
	return func(configuration config.ReadOnlySnapshot, tickMs uint32) state.CharacterTemplate {
		return vars.templateOf(species, configuration, tickMs)
	}
}

// templateOf is what a monster of the species is made from in this form, in a zone whose tick is
// tickMs milliseconds long: the corpse time and the alarm are whole ticks, the alarm rounded up.
func (vars monsterFormVars) templateOf(
	species state.Species, configuration config.ReadOnlySnapshot, tickMs uint32,
) state.CharacterTemplate {
	tickLength := max(tickMs, 1)
	return state.CharacterTemplate{
		Species:     species,
		Stats:       vars.stats.statsOf(configuration),
		Progress:    vars.progress.progressOf(configuration),
		CorpseTicks: uint32(vars.corpseMilliseconds.Get(configuration)) / tickLength,
		Auto: state.AutoMode{
			Enabled:           true,
			PatrolRange:       int32(vars.patrolRange.Get(configuration)),
			PatrolMovePercent: int32(vars.patrolMovePercent.Get(configuration)),
			PatrolMaxDistance: int32(vars.patrolMaxDistance.Get(configuration)),
			ActivityRange:     int32(vars.activityRange.Get(configuration)),
			EngageRange:       int32(vars.engageRange.Get(configuration)),
			ChaseRange:        int32(vars.chaseRange.Get(configuration)),
			TargetKinds:       state.AutoTargetKinds(vars.targetKindsBitmask.Get(configuration)),
			ReactionTicks:     uint32(vars.reactionTicks.Get(configuration)),
			HitReaction:       state.HitReactionKind(vars.hitReaction.Get(configuration)),
			AlarmTicks: (uint32(vars.alarmMilliseconds.Get(configuration)) + tickLength - 1) /
				tickLength,
			RunWhen:         state.RunWhenKind(vars.runWhen.Get(configuration)),
			ThreatRange:     int32(vars.threatRange.Get(configuration)),
			FleeMinDistance: int32(vars.fleeMinDistance.Get(configuration)),
		},
	}
}
