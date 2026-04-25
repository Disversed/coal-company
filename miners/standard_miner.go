package miners

import (
	"context"
	"time"
)

// - Нормальный шахтёр:
// 	- Оплата труда: 50 угля
// 	- Энергия: хватит на 45 добыч угля
// 	- Получает угля за одну добычу: 3
// 	- Перерыв между добычами: 2 секунды
// 	- Характеристики с каждой добычей не прогрессируют

type StandardMiner struct {
	info MinerInfo
}

func NewStandardMiner() Miner {
	info := MinerInfo{
		Salary:          50,
		RemainingEnergy: 45,
		Efficiency:      3,
		BreakDuration:   2 * time.Second,
		EfficiencyBuff:  0,
	}

	return &StandardMiner{info}
}

func (m *StandardMiner) Run(ctx context.Context, channel chan<- Coal) {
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

func (m *StandardMiner) Info() MinerInfo {
	return m.info
}

func (m *StandardMiner) Class() string {
	return "standard"
}
