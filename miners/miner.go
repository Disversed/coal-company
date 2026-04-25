package miners

import (
	"context"
	"encoding/json"
	"time"
)

type Coal int

type MinerInfo struct {
	Salary          Coal
	RemainingEnergy uint
	Efficiency      Coal
	BreakDuration   time.Duration
	EfficiencyBuff  Coal
}

func (info MinerInfo) ToStringJSON() string {
	b, err := json.MarshalIndent(info, "", "    ")
	if err != nil {
		panic(err)
	}

	return string(b)
}

type Miner interface {
	Run(ctx context.Context, channel chan<- Coal)
	Info() MinerInfo
	Class() string
}

func NewMiner(className string) (Miner, error) {
	newMiner, ok := ExistingMiners[className]
	if !ok {
		return nil, ErrNotExistingMinerClass
	}

	return newMiner(), nil
}
