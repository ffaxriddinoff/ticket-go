package services

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"ticket-backend/app/catalogs"
	"ticket-backend/app/integrations/eticket"
	"ticket-backend/app/models"
)

// AvailabilityFingerprint ignores seat counts/prices, so count-only fluctuations
// do not send another message. An empty result resets the fingerprint.
func availabilityFingerprint(trains []eticket.Train) string {
	if len(trains) == 0 {
		return ""
	}
	keys := make([]string, 0)
	for _, train := range trains {
		for _, car := range train.Cars {
			key := train.Number + "|" + train.DepartureDate + "|" + car.Type
			keys = append(keys, key)
			kind, _ := car.WagonType()
			if kind == "seated" {
				for _, tariff := range car.Tariffs {
					if tariff.FreeSeats > 0 {
						keys = append(keys, key+"|"+tariff.ClassServiceType)
					}
				}
			}
		}
	}
	slices.Sort(keys)
	hash := sha256.Sum256([]byte(strings.Join(slices.Compact(keys), "\n")))
	return hex.EncodeToString(hash[:])
}

func watchNotification(watch models.Watch, trains []eticket.Train) string {
	date := ""
	if watch.TripDate != nil {
		date = watch.TripDate.ToDateString()
	}
	var text strings.Builder
	fmt.Fprintf(&text, "🎫 Mos joylar topildi!\n%s → %s\n📅 %s\n", stationName(watch.From), stationName(watch.To), date)
	// Keep one Telegram message below its 4096-character limit.
	for _, train := range trains {
		var block strings.Builder
		fmt.Fprintf(&block, "\n🚆 %s — %s\n%s → %s\n", train.Number, train.Brand, train.DepartureDate, train.ArrivalDate)
		for _, car := range train.Cars {
			fmt.Fprintf(&block, "• %s: %d ta mos joy\n", car.Type, car.FreeSeats)
		}
		if len([]rune(text.String()+block.String())) > 3400 {
			text.WriteString("\nBoshqa mos poyezdlar ham mavjud.\n")
			break
		}
		text.WriteString(block.String())
	}
	text.WriteString("\nJoylar soni o‘zgarishi mumkin. Chiptani E-ticket orqali tekshiring.")
	return text.String()
}

func stationName(code string) string {
	for _, station := range catalogs.Stations {
		if string(station.Code) == code {
			return station.NameUZ
		}
	}
	return code
}
