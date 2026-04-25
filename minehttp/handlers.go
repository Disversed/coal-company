package minehttp

import (
	"encoding/json"
	"errors"
	"fmt"
	"mine_game/company"
	"mine_game/equipment"
	"mine_game/miners"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type mineHttpHandlers struct {
	MineCompany *company.Company
}

func NewMineHandlers(company *company.Company) *mineHttpHandlers {
	return &mineHttpHandlers{
		MineCompany: company,
	}
}

// - Можно получить информацию о требуемом размере оплаты труда для каждого класса шахтёров
/*
pattern: /info/miners
method: GET
info: -

success:
  - status code: 200 (OK)
  - response body: JSON with info about each miner class

fail:
  - status code: 400 (Bad request), 500 (Internal server error)
  - response body: JSON representing error (message + time)
*/
func (h *mineHttpHandlers) HandleGetMinersInfo(w http.ResponseWriter, r *http.Request) {
	classesInfo := make(map[string]miners.MinerInfo, len(miners.ExistingMiners))
	for k, v := range miners.ExistingMiners {
		classesInfo[k] = v().Info()
	}
	b, err := json.MarshalIndent(classesInfo, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Failed to write http response.", err)
		return
	}
}

// - Можно нанять нового
/*
pattern: /company/miners
method: POST
info: JSON in HTTP request body

success:
  - status code: 201 (Created)
  - response body: JSON representing hired miner

fail:
  - status code: 400 (Bad request), 500 (Internal server error),	**402 (Payment required)**
  - response body: JSON representing error (message + time)
*/
func (h *mineHttpHandlers) HandleHireMiner(w http.ResponseWriter, r *http.Request) {
	var hireMinerDto HireMinerDto
	if err := json.NewDecoder(r.Body).Decode(&hireMinerDto); err != nil {
		errDto := NewErrDto(err.Error())
		http.Error(w, errDto.ToStringJSON(), http.StatusBadRequest)
		return
	}

	miner, err := miners.NewMiner(hireMinerDto.Class)
	if err != nil {
		errDto := NewErrDto(err.Error())
		if errors.Is(err, miners.ErrNotExistingMinerClass) {
			http.Error(w, errDto.ToStringJSON(), http.StatusBadRequest)
		} else {
			http.Error(w, errDto.ToStringJSON(), http.StatusInternalServerError)
		}
		return
	}

	if err := h.MineCompany.HireMiner(miner); err != nil {
		errDto := NewErrDto(err.Error())
		if errors.Is(err, company.ErrInsufficientFunds) {
			http.Error(w, errDto.ToStringJSON(), http.StatusPaymentRequired)
		} else {
			http.Error(w, errDto.ToStringJSON(), http.StatusInternalServerError)
		}
		return
	}

	b, err := json.MarshalIndent(miner.Info(), "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Failed to write http response.", err)
		return
	}
}

// - Можно получить список всех работающих в данный момент
// - Можно получить список всех работающих в данный момент, отфильтровав по классу
/*
pattern: /company/miners?class={class_name}
method: GET
info: Query params

success:
  - status code: 200 (OK)
  - response body: JSON representing working miners (optionally: miners of a specific class)

fail:
  - status code: 400 (Bad request), 500 (Internal server error)
  - response body: JSON representing error (message + time)
*/
func (h *mineHttpHandlers) HandleGetWorkingMiners(w http.ResponseWriter, r *http.Request) {
	filter := mux.Vars(r)["class"]

	if _, ok := miners.ExistingMiners[filter]; !ok && filter != "" {
		errDto := NewErrDto(miners.ErrNotExistingMinerClass.Error())
		http.Error(w, errDto.ToStringJSON(), http.StatusBadRequest)
		return
	}

	workingMiners := make(map[string][]miners.MinerInfo)
	for class, arr := range h.MineCompany.GetAllWorkingMiners(filter) {
		workingMiners[class] = make([]miners.MinerInfo, len(arr))
		for i, miner := range arr {
			workingMiners[class][i] = miner.Info()
		}
	}

	b, err := json.MarshalIndent(workingMiners, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Failed to write http response.", err)
		return
	}
}

// - Можно получить информацию о стоимости всех видов оборудования
/*
pattern: /info/equipment
method: GET
info: -

success:
  - status code: 200 (OK)
  - response body: JSON with info about equipment available for purchasing

fail:
  - status code: 400 (Bad request), 500 (Internal server error)
  - response body: JSON representing error (message + time)
*/
func (h *mineHttpHandlers) HandleGetAvailableEquipmentInfo(w http.ResponseWriter, r *http.Request) {
	b, err := json.MarshalIndent(equipment.AvailableEquipment, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Failed to write http response.", err)
		return
	}
}

// - Можно купить новое оборудование
/*
pattern: /company/equipment
method: POST
info: JSON in HTTP request body

success:
  - status code: 201 (Created)
  - response body: JSON representing purchased equipment

fail:
  - status code: 400 (Bad request), 409 (Conflict), 500 (Internal server error),   **402 (Payment required)**
  - response body: JSON representing error (message + time)
*/
func (h *mineHttpHandlers) HandleBuyEquipment(w http.ResponseWriter, r *http.Request) {
	var equipmentDto BuyEquipmentDto
	if err := json.NewDecoder(r.Body).Decode(&equipmentDto); err != nil {
		errDto := NewErrDto(err.Error())
		http.Error(w, errDto.ToStringJSON(), http.StatusBadRequest)
		return
	}

	equipmentName := equipmentDto.EquipmentName
	if err := h.MineCompany.BuyEquipment(equipmentName); err != nil {
		errDto := NewErrDto(err.Error())
		switch err {
		case equipment.ErrNoSuchEquipment:
			http.Error(w, errDto.ToStringJSON(), http.StatusBadRequest)
		case company.ErrEquipmentAlreadyPurchased:
			http.Error(w, errDto.ToStringJSON(), http.StatusConflict)
		case company.ErrInsufficientFunds:
			http.Error(w, errDto.ToStringJSON(), http.StatusPaymentRequired)
		default:
			http.Error(w, errDto.ToStringJSON(), http.StatusInternalServerError)
		}
		return
	}

	purchasedEquipment := equipment.AvailableEquipment[equipmentName]
	h.MineCompany.PassiveIncome += purchasedEquipment.PassiveIncomeBuff
	b, err := json.MarshalIndent(purchasedEquipment, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Failed to write http response.", err)
		return
	}
}

// - Можно получать информацию о том, какое оборудование уже приобретено, а какое — нет
/*
pattern: /company/equipment?purchased={true/false}
method: GET
info: Query params
success:
  - status code: 200 (OK)
  - response body: JSON representing the array of purchased or not purchased equipment

fail:
  - status code: 400 (Bad request), 500 (Internal server error)
  - response body: JSON representing error (message + time)
*/
func (h *mineHttpHandlers) HandleGetCompanyEquipment(w http.ResponseWriter, r *http.Request) {
	purchased := mux.Vars(r)["purchased"]

	isPurchased, err := strconv.ParseBool(purchased)
	if err != nil {
		errDto := NewErrDto(err.Error())
		http.Error(w, errDto.ToStringJSON(), http.StatusBadRequest)
		return
	}

	companyEquipment := h.MineCompany.GetEquipment(isPurchased)
	b, err := json.MarshalIndent(companyEquipment, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Failed to write http response.", err)
		return
	}
}

// - Можно получить промежуточную информацию
// (текущий баланс, сколько каких шахтёров было нанято за всё время, и тд, по желанию)
/*
pattern: /company
method: GET
info: -
success:
  - status code: 200 (OK)
  - response body: JSON representing company

fail:
  - status code: 400 (Bad request), 500 (Internal server error)
  - response body: JSON representing error (message + time)
*/
func (h *mineHttpHandlers) HandleGetCompanyStatistics(w http.ResponseWriter, r *http.Request) {
	statistics := h.MineCompany.GetStatistics()
	b, err := json.MarshalIndent(statistics, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Failed to write http response.", err)
		return
	}
}

// - Можно отправить запрос на завершение игры
/*
pattern: /company/finish
method: TRACE
info: -
success:
  - status code: 200 (OK)
  - response body: JSON representing whether the company has purchased all the equipment or not

fail:
  - status code: 400 (Bad request), 500 (Internal server error)
  - response body: JSON representing error (message + time)
*/
func (h *mineHttpHandlers) HandleSendEndgameRequest(w http.ResponseWriter, r *http.Request) {
	dto := EndGameDto{
		IsMissionCompleted: false,
		Statistics:         h.MineCompany.GetStatistics(),
	}

	if isCompleted := h.MineCompany.CheckMissionCompletion(); isCompleted {
		if err := h.MineCompany.ShutDownCompany(); err != nil {
			errDto := NewErrDto(err.Error())
			if errors.Is(err, company.ErrAlreadyGameOver) {
				http.Error(w, errDto.ToStringJSON(), http.StatusUnavailableForLegalReasons)
			} else {
				http.Error(w, errDto.ToStringJSON(), http.StatusInternalServerError)
			}
			return
		}

		dto.IsMissionCompleted = isCompleted
		gameTime := time.Since(h.MineCompany.GetStartTime())
		dto.GameCompletionTime = &gameTime
	}

	b, err := json.MarshalIndent(dto, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Failed to write http response.", err)
		return
	}
}
