package miners

var ExistingMiners = map[string]func() Miner{
	"small":    NewSmallMiner,
	"standard": NewStandardMiner,
	"strong":   NewStrongMiner,
}
