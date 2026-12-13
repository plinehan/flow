package main

import "math/rand/v2"

var nameAdjectives = []string{
	"amber", "bold", "brave", "bright", "brisk", "calm", "clever", "cosmic",
	"crisp", "daring", "eager", "fancy", "gentle", "glad", "golden", "happy",
	"hardy", "jolly", "keen", "kind", "lively", "lucky", "mellow", "merry",
	"mighty", "nimble", "noble", "plucky", "proud", "quick", "quiet", "rapid",
	"rustic", "shiny", "silent", "snappy", "steady", "sunny", "swift", "tidy",
	"vivid", "warm", "witty", "zesty",
}

var nameNouns = []string{
	"badger", "beacon", "birch", "brook", "canyon", "cedar", "comet", "coral",
	"crane", "delta", "ember", "falcon", "fern", "finch", "fjord", "glacier",
	"harbor", "heron", "island", "juniper", "lagoon", "lark", "lynx", "maple",
	"meadow", "nebula", "orchid", "otter", "pebble", "pine", "prairie", "quartz",
	"raven", "reef", "river", "sparrow", "summit", "thistle", "tundra", "valley",
	"walrus", "willow", "wren", "zephyr",
}

// randomName returns a random "adjective-noun" pair for readable branch names.
func randomName() string {
	return nameAdjectives[rand.IntN(len(nameAdjectives))] + "-" + nameNouns[rand.IntN(len(nameNouns))]
}
