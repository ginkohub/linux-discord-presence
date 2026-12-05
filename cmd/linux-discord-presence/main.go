package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ginkohub/linux-discord-presence/internal/activity"
	"github.com/ginkohub/linux-discord-presence/internal/app"
	"github.com/ginkohub/linux-discord-presence/internal/config"
	"github.com/ginkohub/linux-discord-presence/internal/detect"
	"github.com/ginkohub/linux-discord-presence/internal/service"
	"github.com/ginkohub/linux-discord-presence/internal/tray"
)

func main() {
	log.SetFlags(log.Ltime)
	log.SetPrefix("presence: ")

	var (
		configPath = flag.String("config", config.DefaultPath(), "path to config.json")
		dryRun     = flag.Bool("dry-run", false, "print the detected window without connecting to Discord")
		once       = flag.Bool("once", false, "detect once, print window and activity as JSON, then exit")
		verbose    = flag.Bool("verbose", false, "log window changes and connection attempts")
		socket     = flag.String("socket", "", "explicit Discord IPC socket path (default: auto-detect)")
		noTray     = flag.Bool("no-tray", false, "do not create a system tray icon")
		install    = flag.Bool("install", false, "install and start the systemd user service")
		uninstall  = flag.Bool("uninstall", false, "stop and remove the systemd user service")
	)
	flag.Parse()

	if *install || *uninstall {
		if *install && *uninstall {
			log.Fatal("use --install or --uninstall, not both")
		}
		if *install {
			exe, err := executablePath()
			if err != nil {
				log.Fatal(err)
			}
			if err := service.Install(exe, *configPath); err != nil {
				log.Fatal(err)
			}
			path, _ := service.UnitPath()
			if bin, err := service.BinaryPath(); err == nil {
				log.Printf("installed %s", bin)
			}
			log.Printf("installed %s", path)
			log.Printf("enabled and started %s", service.UnitName)
			cfg, _, err := config.Load(*configPath)
			switch {
			case err != nil:
				log.Printf("warning: %v", err)
			case cfg.ClientID == "":
				log.Printf("warning: client_id is empty in %s; set it before the service starts", *configPath)
			}
		} else {
			if err := service.Uninstall(); err != nil {
				log.Fatal(err)
			}
			path, _ := service.UnitPath()
			log.Printf("removed %s", path)
			if bin, err := service.BinaryPath(); err == nil {
				log.Printf("removed %s", bin)
			}
		}
		return
	}

	cfg, created, err := config.Load(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	if created {
		log.Printf("created %s", *configPath)
	}
	if cfg.ClientID == "" && !*dryRun && !*once {
		if !stdinIsTerminal() {
			log.Fatalf("client_id is empty in %s\ncreate a Discord application and copy its Application ID:\nhttps://discord.com/developers/applications", *configPath)
		}
		id, err := promptClientID()
		if err != nil {
			log.Fatal(err)
		}
		cfg.ClientID = id
		if err := config.Write(*configPath, cfg); err != nil {
			log.Fatal(err)
		}
		log.Printf("saved client_id to %s", *configPath)
	}
	log.Printf("application id: %s", cfg.ClientID)

	builder, err := activity.NewBuilder(cfg)
	if err != nil {
		log.Fatal(err)
	}
	det, err := detect.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	if *once {
		app.RunOnce(det, builder)
		return
	}

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithCancel(sigCtx)
	defer cancel()

	var tr *tray.Tray
	if !*noTray && !*dryRun {
		t, err := tray.New(*configPath, cancel)
		if err != nil {
			log.Printf("tray disabled: %v", err)
		} else {
			tr = t
			defer tr.Close()
			log.Printf("tray icon registered")
		}
	}

	log.Printf("window backend: %s", det.Name())
	app.Run(ctx, cfg, det, builder, app.Options{
		DryRun:     *dryRun,
		Verbose:    *verbose,
		Socket:     *socket,
		ConfigPath: *configPath,
		Tray:       tr,
	})
}

func executablePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Abs(exe)
}

func stdinIsTerminal() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func promptClientID() (string, error) {
	fmt.Fprintln(os.Stderr, "Discord Application ID")
	fmt.Fprintln(os.Stderr, "create one at https://discord.com/developers/applications")
	fmt.Fprint(os.Stderr, "> ")

	reader := bufio.NewReader(os.Stdin)
	for i := 0; i < 3; i++ {
		line, err := reader.ReadString('\n')
		if err != nil && line == "" {
			return "", fmt.Errorf("read Application ID: %w", err)
		}
		id := strings.TrimSpace(line)
		if config.ValidClientID(id) {
			return id, nil
		}
		fmt.Fprint(os.Stderr, "not a Discord Application ID (a 17-20 digit number), try again: ")
	}
	return "", errors.New("no valid Application ID given")
}
