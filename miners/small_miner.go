package miners

import (
	"context"
	"time"
)

// - Маленький шахтёр:
// 	- Оплата труда: 5 угля
// 	- Энергии хватит на: 30 добыч угля
// 	- Получает за одну добычу: 1 уголь
// 	- Перерыв между добычами: 3 секунды
// 	- Характеристики с каждой добычей не прогрессируют

type SmallMiner struct {
	info MinerInfo
}

func NewSmallMiner() Miner {
	info := MinerInfo{
		Salary:          5,
		RemainingEnergy: 30,
		Efficiency:      1,
		BreakDuration:   3 * time.Second,
		EfficiencyBuff:  0,
	}

	return &SmallMiner{info}
}

func (m *SmallMiner) Run(ctx context.Context, channel chan<- Coal) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(m.info.BreakDuration):
			if m.info.RemainingEnergy > 0 {
				channel <- Coal(m.info.Efficiency)
				m.info.RemainingEnergy--
				m.info.Efficiency += m.info.EfficiencyBuff
			} else {
				return
			}
		}
	}
}

func (m *SmallMiner) Info() MinerInfo {
	return m.info
}

func (m *SmallMiner) Class() string {
	return "small"
}
