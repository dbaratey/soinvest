package coinvest

import (
	"strings"

	"github.com/soinvest/soinvest/backend/internal/domain"
)

// LotType — тип объекта лота.
type LotType string

const (
	LotTypeApartment LotType = "apartment"
	LotTypeCar       LotType = "car"
	LotTypePremises  LotType = "premises"
	LotTypeGarage    LotType = "garage"
)

func ParseLotType(s string) (LotType, error) {
	switch LotType(strings.TrimSpace(s)) {
	case LotTypeApartment, LotTypeCar, LotTypePremises, LotTypeGarage:
		return LotType(strings.TrimSpace(s)), nil
	default:
		return "", domain.Invalid("Выберите тип лота: квартира, автомобиль, помещение или гараж")
	}
}

func (t LotType) Label() string {
	switch t {
	case LotTypeApartment:
		return "Квартира"
	case LotTypeCar:
		return "Автомобиль"
	case LotTypePremises:
		return "Помещение"
	case LotTypeGarage:
		return "Гараж"
	default:
		return string(t)
	}
}

func AllLotTypes() []LotType {
	return []LotType{LotTypeApartment, LotTypeCar, LotTypePremises, LotTypeGarage}
}
