package company

import (
	"context"
	"maps"
	"mine_game/equipment"
	"mine_game/miners"
	"sync"
	"time"
)

type Company struct {
	mtx                sync.RWMutex
	Ctx                context.Context
	ctxCancel          context.CancelFunc
	coalChannel        chan miners.Coal
	startTime          time.Time
	Coal               miners.Coal
	CompanyMiners      map[string][]miners.Miner
	PurchasedEquipment map[string]equipment.Equipment
	PassiveIncome      miners.Coal
}

type CompanyStatistics struct {
	CurrentCoalValue   miners.Coal
	AllHiredMiners     map[string]int
	PurchasedEquipment map[string]equipment.Equipment
	PassiveIncome      miners.Coal
}

func NewCompany(ctx context.Context, ctxCancel context.CancelFunc, coalChannel chan miners.Coal) *Company {
	newCompany := &Company{
		Ctx:                ctx,
		ctxCancel:          ctxCancel,
		coalChannel:        coalChannel,
		startTime:          time.Now(),
		Coal:               0,
		CompanyMiners:      make(map[string][]miners.Miner),
		PurchasedEquipment: make(map[string]equipment.Equipment),
		PassiveIncome:      20000,
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(1 * time.Second):
				coalChannel <- newCompany.PassiveIncome
			}
		}
	}()

	go func() {
		for v := range coalChannel {
			newCompany.Coal += v
		}
	}()

	return newCompany
}

func (c *Company) GetStatistics() CompanyStatistics {
	c.mtx.RLock()
	defer c.mtx.RUnlock()

	allHiredMiners := make(map[string]int, len(c.CompanyMiners))
	for class, miners := range c.CompanyMiners {
		allHiredMiners[class] = len(miners)
	}

	purchasedEquipment := make(map[string]equipment.Equipment)
	maps.Copy(purchasedEquipment, c.PurchasedEquipment)

	return CompanyStatistics{
		CurrentCoalValue:   c.Coal,
		AllHiredMiners:     allHiredMiners,
		PurchasedEquipment: purchasedEquipment,
		PassiveIncome:      c.PassiveIncome,
	}
}

func (c *Company) HireMiner(m miners.Miner) error {
	minerSalary := m.Info().Salary

	c.mtx.RLock()
	defer c.mtx.RUnlock()
	if c.Coal < minerSalary {
		return ErrInsufficientFunds
	} else {
		c.Coal -= minerSalary
		c.CompanyMiners[m.Class()] = append(c.CompanyMiners[m.Class()], m)
		go m.Run(c.Ctx, c.coalChannel)
	}

	return nil
}

func (c *Company) GetAllWorkingMiners(className string) map[string][]miners.Miner {
	workingMiners := make(map[string][]miners.Miner)

	c.mtx.RLock()
	defer c.mtx.RUnlock()
	if className == "" {
		for class, miners := range c.CompanyMiners {
			for _, miner := range miners {
				if miner.Info().RemainingEnergy > 0 {
					workingMiners[class] = append(workingMiners[class], miner)
				}
			}
		}
		return workingMiners
	}

	for _, miner := range c.CompanyMiners[className] {
		if miner.Info().RemainingEnergy > 0 {
			workingMiners[className] = append(workingMiners[className], miner)
		}
	}

	return workingMiners
}

func (c *Company) BuyEquipment(name string) error {
	desiredEquipment, ok := equipment.AvailableEquipment[name]
	if !ok {
		return equipment.ErrNoSuchEquipment
	}

	if _, ok := c.PurchasedEquipment[name]; ok {
		return ErrEquipmentAlreadyPurchased
	}

	c.mtx.RLock()
	defer c.mtx.RUnlock()
	if c.Coal < desiredEquipment.Cost {
		return ErrInsufficientFunds
	} else {
		c.Coal -= desiredEquipment.Cost
		c.PurchasedEquipment[name] = desiredEquipment
	}

	return nil
}

func (c *Company) GetEquipment(isPurchased bool) map[string]equipment.Equipment {
	equipmentMap := make(map[string]equipment.Equipment)

	c.mtx.RLock()
	defer c.mtx.RUnlock()
	if isPurchased {
		maps.Copy(equipmentMap, c.PurchasedEquipment)
	} else {
		for k, v := range equipment.AvailableEquipment {
			if _, ok := c.PurchasedEquipment[k]; !ok {
				equipmentMap[k] = v
			}
		}
	}

	return equipmentMap
}

func (c *Company) CheckMissionCompletion() bool {
	c.mtx.RLock()
	defer c.mtx.RUnlock()

	for k := range equipment.AvailableEquipment {
		if _, ok := c.PurchasedEquipment[k]; !ok {
			return false
		}
	}

	return true
}

func (c *Company) GetStartTime() time.Time {
	return c.startTime
}

func (c *Company) ShutDownCompany() error {
	select {
	case <-c.Ctx.Done():
		return ErrAlreadyGameOver
	default:
		c.ctxCancel()
		close(c.coalChannel)
	}

	return nil
}
