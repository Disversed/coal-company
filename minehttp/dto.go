package minehttp

import (
	"encoding/json"
	"mine_game/company"
	"time"
)

type HireMinerDto struct {
	Class string
}

type BuyEquipmentDto struct {
	EquipmentName string
}

type ErrDto struct {
	Message string
	Time    time.Time
}

func NewErrDto(errMessage string) ErrDto {
	return ErrDto{
		Message: errMessage,
		Time:    time.Now(),
	}
}

func (e ErrDto) ToStringJSON() string {
	b, err := json.MarshalIndent(e, "", "    ")
	if err != nil {
		panic(err)
	}

	return string(b)
}

type EndGameDto struct {
	IsMissionCompleted bool
	Statistics         company.CompanyStatistics
	GameCompletionTime *time.Duration
}
