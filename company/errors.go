package company

import "errors"

var ErrInsufficientFunds = errors.New("Your company doesn't have enough coal.")
var ErrEquipmentAlreadyPurchased = errors.New("Your company has already purchased this equipment.")
var ErrAlreadyGameOver = errors.New("Your game session is over.")
