package services

import (
	"slices"
	"ticket-backend/app/dto"
	"ticket-backend/app/integrations/eticket"
)

type MatchService struct{}

func NewMatchService() *MatchService { return &MatchService{} }

// Filter returns copies: one watch must not mutate upstream results shared by other watches.
func (s *MatchService) Filter(trains []eticket.Train, filters dto.WatchFiltersDTO) []eticket.Train {
	result := s.filterTrainsByNumber(trains, filters.Trains)
	result = s.filterWagonsByType(result, filters.WagonTypes)
	result = s.filterEmptySeats(result)
	result = s.filterClasses(result, filters.Classes)
	return s.filterPositionAndZone(result, filters.Position, filters.Zone)
}

func (s *MatchService) filterTrainsByNumber(trains []eticket.Train, numbers []string) []eticket.Train {
	result := make([]eticket.Train, 0, len(trains))
	for _, train := range trains {
		if len(numbers) == 0 || slices.Contains(numbers, train.Number) {
			result = append(result, train)
		}
	}
	return result
}

func (s *MatchService) filterWagonsByType(trains []eticket.Train, types []dto.WagonType) []eticket.Train {
	if len(types) == 0 {
		return trains
	}
	return s.filterCars(trains, func(car eticket.Car) (eticket.Car, bool) {
		wagonType, known := car.WagonType()
		return car, known && slices.Contains(types, wagonType)
	})
}

func (s *MatchService) filterEmptySeats(trains []eticket.Train) []eticket.Train {
	return s.filterCars(trains, func(car eticket.Car) (eticket.Car, bool) { return car, car.FreeSeats > 0 })
}

func (s *MatchService) filterClasses(trains []eticket.Train, classes []string) []eticket.Train {
	if len(classes) == 0 {
		return trains
	}
	result := make([]eticket.Train, 0, len(trains))
	for _, train := range trains {
		// The form's class filter applies to Afrosiyob / Jaloliddin Manguberdi only.
		if !train.IsHighSpeed() {
			result = append(result, train)
			continue
		}
		filtered := s.filterCars([]eticket.Train{train}, func(car eticket.Car) (eticket.Car, bool) {
			tariffs := make([]eticket.Tariff, 0, len(car.Tariffs))
			seats := 0
			for _, tariff := range car.Tariffs {
				class, known := tariff.ServiceClass()
				if known && tariff.FreeSeats > 0 && slices.Contains(classes, class) {
					tariffs = append(tariffs, tariff)
					seats += tariff.FreeSeats
				}
			}
			car.Tariffs = tariffs
			car.FreeSeats = min(car.FreeSeats, seats)
			return car, car.FreeSeats > 0
		})
		result = append(result, filtered...)
	}
	return result
}

func (s *MatchService) filterPositionAndZone(trains []eticket.Train, position dto.Position, zone dto.Zone) []eticket.Train {
	return s.filterCars(trains, func(car eticket.Car) (eticket.Car, bool) {
		allPositions := position == "" || position == dto.PositionAll
		wagonType, _ := car.WagonType()
		noSide := zone == dto.ZoneNoSide && wagonType == dto.WagonTypePlatzkart
		if allPositions && !noSide {
			return car, car.FreeSeats > 0
		}
		if car.SeatDetail == nil {
			return car, false
		}
		detail := car.SeatDetail
		lower, upper := max(0, detail.Down), max(0, detail.Up)
		if !noSide {
			lower += max(0, detail.LateralDn)
			upper += max(0, detail.LateralUp)
		}
		seats := lower + upper
		switch position {
		case dto.PositionLower:
			seats = lower
		case dto.PositionUpper:
			seats = upper
		}
		// FreeComp counts whole compartments, not additional seats.
		car.FreeSeats = min(car.FreeSeats, seats)
		return car, car.FreeSeats > 0
	})
}

func (s *MatchService) filterCars(trains []eticket.Train, filter func(eticket.Car) (eticket.Car, bool)) []eticket.Train {
	result := make([]eticket.Train, 0, len(trains))
	for _, train := range trains {
		cars := make([]eticket.Car, 0, len(train.Cars))
		for _, car := range train.Cars {
			if selected, matches := filter(car); matches {
				cars = append(cars, selected)
			}
		}
		if len(cars) > 0 {
			train.Cars = cars
			result = append(result, train)
		}
	}
	return result
}
