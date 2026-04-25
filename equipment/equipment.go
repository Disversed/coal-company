package equipment

import "mine_game/miners"

type Equipment struct {
	Cost              miners.Coal
	PassiveIncomeBuff miners.Coal
}

func NewEquipment(cost miners.Coal, passiveIncomeBuff miners.Coal) Equipment {
	return Equipment{
		Cost:              cost,
		PassiveIncomeBuff: passiveIncomeBuff,
	}
}

// - Кирки. Стоимость: 3000 угля
// - Вентиляция в шахту. Стоимость: 15000 угля
// - Вагонетки. Стоимость: 50000 угля

var AvailableEquipment = map[string]Equipment{
	"Pickaxes":    NewEquipment(3000, 100),
	"Ventilation": NewEquipment(15000, 500),
	"Trolleys":    NewEquipment(50000, 1000),
}
