package bootstrap

import (
	"context"
	"ticket-backend/app/facades"
	"ticket-backend/app/services"

	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/contracts/schedule"
)

// WatchSchedule also cancels in-flight checks before the framework waits for
// scheduled callbacks to finish during a graceful shutdown.
type WatchSchedule struct {
	ctx    context.Context
	cancel context.CancelFunc
}

func (r *WatchSchedule) Events() []schedule.Event {
	if !facades.Config().GetBool("watch_monitor.enabled", false) {
		return nil
	}
	r.ctx, r.cancel = context.WithCancel(context.Background())
	monitor := services.NewWatchMonitorService()
	run := func(tier string) func() {
		return func() {
			if err := monitor.CheckActiveWatches(r.ctx, services.CheckOptions{Tier: tier, Notify: true}); err != nil && r.ctx.Err() == nil {
				facades.Log().Errorf("watch batch failed: tier=%s error=%v", tier, err)
			}
		}
	}
	return []schedule.Event{
		facades.Schedule().Call(run("premium")).Name("watch-premium").EveryFiveSeconds().SkipIfStillRunning(),
		facades.Schedule().Call(run("free")).Name("watch-free").EveryMinute().SkipIfStillRunning(),
	}
}
func (r *WatchSchedule) Runners() []foundation.Runner {
	if r.ctx == nil {
		return nil
	}
	return []foundation.Runner{r}
}
func (r *WatchSchedule) Signature() string     { return "ticket:watch-lifecycle" }
func (r *WatchSchedule) ShouldRun() bool       { return r.ctx != nil }
func (r *WatchSchedule) Run() error            { return nil }
func (r *WatchSchedule) Shutdown() error       { r.cancel(); return nil }
func (r *WatchSchedule) ShutdownPriority() int { return -10 }
