package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ginkohub/linux-discord-presence/internal/activity"
	"github.com/ginkohub/linux-discord-presence/internal/config"
	"github.com/ginkohub/linux-discord-presence/internal/detect"
	"github.com/ginkohub/linux-discord-presence/internal/discord"
	"github.com/ginkohub/linux-discord-presence/internal/tray"
)

// Options controls the run loop.
type Options struct {
	DryRun     bool
	Verbose    bool
	Socket     string
	ConfigPath string
	Tray       *tray.Tray
}

// Resending also notices a Discord restart that kept the socket half open.
const heartbeat = 60 * time.Second

// RunOnce detects the focused window, prints the activity as JSON and returns.
func RunOnce(d detect.Detector, builder *activity.Builder) {
	w, err := d.Active()
	if errors.Is(err, detect.ErrNoWindow) {
		fmt.Println(`{"window": null, "activity": null}`)
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	act, excluded := builder.Build(w)
	out := struct {
		Window   activity.Window    `json:"window"`
		Activity *activity.Activity `json:"activity"`
		Excluded bool               `json:"excluded,omitempty"`
	}{Window: w, Activity: act, Excluded: excluded}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		log.Fatal(err)
	}
}

// Run polls the focused window until ctx is cancelled and mirrors it to Discord.
func Run(ctx context.Context, cfg *config.Config, d detect.Detector, builder *activity.Builder, opts Options) {
	var (
		rpc         *discord.Client
		shownJSON   = []byte("null") // what Discord currently shows
		sentAny     bool
		lastSent    time.Time
		limiter     = discord.NewLimiter()
		nextTry     time.Time
		backoff     = time.Second
		lastConErr  string
		lastDetErr  string
		clearedJSON []byte // activity the user hid from the tray
		frozenJSON  []byte // activity to keep while frozen
		wasFrozen   bool
		configMod   time.Time
		configSize  int64
		pollEvery   = cfg.PollInterval()
	)

	if opts.ConfigPath != "" {
		if info, err := os.Stat(opts.ConfigPath); err == nil {
			configMod, configSize = info.ModTime(), info.Size()
		}
	}

	ticker := time.NewTicker(pollEvery)
	defer ticker.Stop()
	defer func() {
		if rpc != nil {
			if sentAny {
				_ = rpc.SetActivity(nil)
			}
			rpc.Close()
		}
	}()

	for {
		if opts.ConfigPath != "" {
			if info, err := os.Stat(opts.ConfigPath); err == nil &&
				(!info.ModTime().Equal(configMod) || info.Size() != configSize) {
				configMod, configSize = info.ModTime(), info.Size()
				newCfg, _, err := config.Load(opts.ConfigPath)
				if err != nil {
					log.Printf("reload config: %v", err)
				} else if newBuilder, err := activity.NewBuilder(newCfg); err != nil {
					log.Printf("reload config: %v", err)
				} else if newDet, err := detect.New(newCfg); err != nil {
					log.Printf("reload config: %v", err)
				} else {
					if newCfg.ClientID != cfg.ClientID {
						// A different application needs a fresh connection and
						// must republish instead of reusing the old state.
						if rpc != nil {
							_ = rpc.SetActivity(nil)
							rpc.Close()
							rpc = nil
						}
						shownJSON = []byte("null")
						sentAny = false
						nextTry = time.Time{}
						lastSent = time.Time{}
						lastConErr = ""
					}
					if every := newCfg.PollInterval(); every != pollEvery {
						pollEvery = every
						ticker.Reset(every)
					}
					cfg, builder, d = newCfg, newBuilder, newDet
					log.Printf("config reloaded from %s", opts.ConfigPath)
				}
			}
		}

		paused := opts.Tray != nil && opts.Tray.Paused()
		frozen := opts.Tray != nil && opts.Tray.Frozen()

		// Freeze captures whatever Discord currently shows on the first tick
		// after the menu click, then keeps that activity regardless of focus.
		if frozen && !wasFrozen && string(shownJSON) != "null" {
			frozenJSON = append([]byte(nil), shownJSON...)
		}
		wasFrozen = frozen

		// "Clear presence" drops what Discord shows. Keep it hidden while the
		// same window stays focused, so the next poll does not restore it.
		if opts.Tray != nil && opts.Tray.TakeClear() && string(shownJSON) != "null" {
			clearedJSON = append([]byte(nil), shownJSON...)
		}

		var act *activity.Activity
		if frozen && !paused {
			act = decodeActivity(frozenJSON)
		}
		if !paused && !frozen {
			w, err := d.Active()
			switch {
			case errors.Is(err, detect.ErrNoWindow):
				lastDetErr = ""
				// When focus is lost (clicking desktop, panel, alt-tabbing, etc.),
				// keep the last app visible instead of clearing the presence.
				act = decodeActivity(shownJSON)
				if opts.Verbose && act != nil {
					log.Printf("window: no focus (lost focus, keeping last)")
				}
			case err != nil:
				// Ignore transient read failures such as a screen lock and keep
				// the last presence.
				if err.Error() != lastDetErr {
					log.Printf("detect window: %v", err)
					lastDetErr = err.Error()
				}
				act = decodeActivity(shownJSON)
			default:
				lastDetErr = ""
				var excluded bool
				act, excluded = builder.Build(w)
				if excluded || act == nil {
					// Blacklisted app or empty window: keep the previous app
					// visible rather than clearing.
					act = decodeActivity(shownJSON)
				}
				if opts.Verbose {
					switch {
					case excluded:
						log.Printf("window: %s | %s (excluded, keeping last)", w.App, w.Title)
					default:
						log.Printf("window: %s | %s", w.App, w.Title)
					}
				}
			}
		}

		actJSON, _ := json.Marshal(act)
		if len(clearedJSON) > 0 {
			if string(actJSON) == string(clearedJSON) {
				act = nil
				actJSON = []byte("null")
			} else {
				clearedJSON = nil
			}
		}
		if !paused && opts.Tray != nil {
			opts.Tray.SetActivity(activity.Line(act))
		}
		changed := string(actJSON) != string(shownJSON)

		if opts.DryRun {
			if changed {
				printActivity(act)
				shownJSON = actJSON
			}
		} else {
			now := time.Now()
			if rpc == nil && act != nil && !paused && now.After(nextTry) {
				client, err := discord.Connect(cfg.ClientID, opts.Socket)
				if err != nil {
					backoff = minDuration(backoff*2, time.Minute)
					nextTry = now.Add(backoff)
					if err.Error() != lastConErr {
						log.Printf("discord: %v", err)
						lastConErr = err.Error()
					}
				} else {
					rpc = client
					backoff = time.Second
					lastConErr = ""
					log.Printf("connected to Discord (%s)", client.Socket)
				}
			}

			if rpc != nil {
				heartbeatDue := act != nil && now.Sub(lastSent) >= heartbeat
				if changed || heartbeatDue {
					if limiter.Allow(now) {
						if err := rpc.SetActivity(act); err != nil {
							log.Printf("set presence: %v", err)
							rpc.Close()
							rpc = nil
							nextTry = now.Add(backoff)
							backoff = minDuration(backoff*2, time.Minute)
						} else {
							lastSent = now
							limiter.Record(now)
							shownJSON = actJSON
							sentAny = act != nil
							if changed && opts.Verbose {
								printActivity(act)
							}
						}
					}
					// If rate-limited, leave shownJSON untouched so the update
					// dispatches on the subsequent tick once the token bucket permits.
				}
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func printActivity(act *activity.Activity) {
	if act == nil {
		log.Printf("cleared")
		return
	}
	log.Printf("activity: %s", activity.Line(act))
}

// decodeActivity reconstructs the last shown activity after a detection blip
// or an excluded window.
func decodeActivity(data []byte) *activity.Activity {
	if len(data) == 0 || string(data) == "null" {
		return nil
	}
	var act activity.Activity
	if err := json.Unmarshal(data, &act); err != nil {
		return nil
	}
	return &act
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}
