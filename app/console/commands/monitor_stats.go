package commands

import (
	"context"
	"fmt"
	"strconv"
	"ticket-backend/app/catalogs"
	"ticket-backend/app/services"
	"time"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"
)

type MonitorStats struct{}

func (r *MonitorStats) Signature() string { return "monitor:stats" }

func (r *MonitorStats) Description() string {
	return "Show lifetime monitoring statistics or counters for one watch"
}

func (r *MonitorStats) Extend() command.Extend {
	return command.Extend{Category: "watch", Flags: []command.Flag{
		&command.StringFlag{Name: "watch", Usage: "Show statistics for a positive watch ID"},
	}}
}

func (r *MonitorStats) Handle(ctx console.Context) error {
	if len(ctx.Arguments()) > 0 {
		return fmt.Errorf("foydalanish: artisan monitor:stats [--watch=12]")
	}
	queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	service := services.NewMonitorStatsService()
	if value := ctx.Option("watch"); ctx.Instance().IsSet("watch") {
		id, err := strconv.ParseUint(value, 10, strconv.IntSize)
		if err != nil || id == 0 {
			return fmt.Errorf("--watch uchun musbat watch ID kiriting")
		}
		watch, err := service.Watch(queryCtx, uint(id))
		if err != nil {
			return err
		}
		ctx.Line(fmt.Sprintf("Watch #%d — %s → %s", watch.ID, statsStationName(watch.From), statsStationName(watch.To)))
		if watch.TripDate != nil {
			ctx.Line("Safar sanasi:   " + watch.TripDate.ToDateString())
		}
		r.printCounters(ctx, watch.SuccessCount, watch.FailCount)
		if watch.LastCheckedAt != nil {
			ctx.Line("Oxirgi tekshiruv: " + watch.LastCheckedAt.ToDateTimeString())
		}
		if watch.LastCheckError != nil {
			ctx.Line("Oxirgi xato: " + *watch.LastCheckError)
		}
		return nil
	}
	stat, err := service.Summary(queryCtx)
	if err != nil {
		return err
	}
	ctx.Line("Monitoring statistikasi")
	r.printCounters(ctx, stat.SuccessCount, stat.FailCount)
	if stat.CreatedAt != nil {
		ctx.Line("Hisob boshlandi: " + stat.CreatedAt.ToDateTimeString())
	}
	return nil
}

func (r *MonitorStats) printCounters(ctx console.Context, success, fail uint64) {
	ctx.Line(fmt.Sprintf("Jami tekshiruv:  %d", success+fail))
	ctx.Line(fmt.Sprintf("Muvaffaqiyatli:  %d", success))
	ctx.Line(fmt.Sprintf("Xato:           %d", fail))
}

func statsStationName(code string) string {
	for _, station := range catalogs.Stations {
		if string(station.Code) == code {
			return station.NameUZ
		}
	}
	return code
}
