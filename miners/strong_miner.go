package miners

import (
	"context"
	"time"
)

// - Сильный шахтёр:
//     - Оплата труда: 450 угля
//     - Энергия: хватит на 60 добыч угля
//     - Получает угля за одну добычу: 10
//     - Перерыв между добычами: 1 секнда
//     - С каждой новой добычей, характеристика "Получает угля за одну добычу" увеличивается на 3 единицы

type StrongMiner struct {
	info MinerInfo
}

func NewStrongMiner() Miner {
	info := MinerInfo{
		Salary:          450,
		RemainingEnergy: 60,
		Efficiency:      10,
		BreakDuration:   1 * time.Second,
		EfficiencyBuff:  3,
	}

	return &StrongMiner{info}
}

func (m *StrongMiner) Run(ctx context.Context, channel chan<- Coal) {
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

func (m *StrongMiner) Info() MinerInfo {
	return m.info
}

func (m *StrongMiner) Class() string {
	return "strong"
}
