package cli

import (
	"flag"
	"fmt"
	"frozeniron/config"
	"frozeniron/installer"
	"frozeniron/masterserver"
	"frozeniron/updatecheck"
	"frozeniron/util"
	"frozeniron/webui"
	"frozeniron/webui/handlers"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"
)

func Run() {
	var err error

	vers := util.GetVersion()

	installNow := false
	forceInstall := false
	installAndExit := false
	flag.BoolVar(&installNow, "installNow", false, "install now")
	flag.BoolVar(&forceInstall, "forceInstall", false, "force install")
	flag.BoolVar(&installAndExit, "installAndExit", false, "install and exit")

	flag.Usage = func() {
		fmt.Println("frozeniron, MGSV:TPP co-op mod (continues dynamite by unknown321)")
		dirty := ""
		if vers.Dirty {
			dirty = ", dirty"
		}
		fmt.Printf("Version %s (%s)%s\n", vers.Date, vers.Commit, dirty)
		fmt.Println()

		fmt.Printf("Usage of %s:\n", os.Args[0])
		fmt.Printf("\t%s [OPTION]\n", os.Args[0])
		fmt.Println()

		flag.PrintDefaults()
	}

	flag.Parse()

	slog.Info("frozeniron, MGSV:TPP co-op mod", "version", vers.Tag, "commit", vers.Commit, "build time", vers.Date, "dirty", vers.Dirty)

	if _, err = os.Stat("mgsvtpp.exe"); err != nil {
		slog.Error("mgsvtpp.exe not found. Press Enter to exit.")
		var a []byte
		_, _ = fmt.Scanln(&a)
		os.Exit(1)
	}

	conf := config.Config{}
	if !conf.Exists() {
		slog.Info("Creating default config")
		if err = conf.Default(); err != nil {
			slog.Error("Config", "error", err.Error())
			slog.Error("Press Enter to exit.")
			var a []byte
			_, _ = fmt.Scanln(&a)
			os.Exit(1)
		}
		slog.Info("Config created")
	}

	if err = conf.Load(); err != nil {
		slog.Error("Config load", "error", err.Error())
		slog.Error("Press Enter to exit.")
		var a []byte
		_, _ = fmt.Scanln(&a)
		os.Exit(1)
	}

	if installNow {
		conf.Dynamite.SkipConfig = true
	}

	// Bind the Web UI port before anything else starts. A second instance
	// fails here and exits, so its health check never polls the first
	// instance's /healthcheck and opens the browser.
	var uiListener net.Listener
	// where the Web UI really listens: Listen may pick another port for this session, which is not saved
	uiAddress := conf.Dynamite.UIAddress
	if !installNow {
		uiListener, err = webui.Listen(conf.Dynamite.UIAddress)
		if err != nil {
			slog.Error("Web UI cannot listen", "address", conf.Dynamite.UIAddress, "error", err.Error())
			slog.Error("Another program uses this address, probably a frozeniron installer that is already running. " +
				"Close it, or set UIAddress under [Dynamite] in dynamite/dynamite.ini to another address.")
			slog.Error("Press Enter to exit.")
			var a []byte
			_, _ = fmt.Scanln(&a)
			os.Exit(1)
		}
		uiAddress = uiListener.Addr().String()
	}

	slog.Info("Checking for updates")
	hasUpdate, tag, err := updatecheck.Check()
	if err != nil {
		slog.Warn("Update check failed", "error", err.Error())
	} else {
		if hasUpdate {
			slog.Info("New update found", "new version", tag, "old version", vers.Tag)
			handlers.HasUpdate = true
		} else {
			slog.Info("No updates found")
		}
	}

	var StartLocalServer = make(chan bool, 1)

	// install
	go func(c *config.Config, ls chan bool) {
		for {
			select {
			case <-handlers.StartInstallChan:
				buildVersion := util.GetVersionTime()
				slog.Info("Install?", "installed", conf.Dynamite.Installed, "config version", conf.Dynamite.Version, "build version", buildVersion)
				if conf.Dynamite.Installed && (conf.Dynamite.Version >= buildVersion) && !forceInstall {
					slog.Info("already installed")
					handlers.InstallStat.Done = true
					handlers.InstallStat.Error = ""
					StartLocalServer <- true
				} else {
					handlers.InstallStat.Done = false
					handlers.InstallStat.Error = ""
					handlers.InstallStat.MetaTag = ""

					if err = installer.Install(c); err != nil {
						slog.Error("install", "error", err.Error())
						handlers.InstallStat.Error = err.Error()
						handlers.InstallStat.Done = true
					} else {
						handlers.InstallStat.Error = ""
						handlers.InstallStat.Done = true
						slog.Info("installed data")
						slog.Info("done")
						if installAndExit {
							slog.Info("Exiting per user request")
							os.Exit(0)
						}
						StartLocalServer <- true
					}
				}
			}
		}
	}(&conf, StartLocalServer)

	// fuse
	go func(c *config.Config, ls chan bool) {
	Loop:
		for {
			select {
			case <-ls:
				if c.Dynamite.UseLocalMasterServer {
					masterserver.Run()
					break Loop
				} else {
					slog.Info("Using remote master server", "address", c.MasterServer.URL)
				}
			}
		}
	}(&conf, StartLocalServer)

	// healthcheck that opens web ui as soon as it's up
	go func(c *config.Config, ls chan bool) {
		if c.Dynamite.SkipConfig {
			slog.Info("NOT opening WebUI in browser (SkipConfig=true)")
			if c.Dynamite.UseLocalMasterServer {
				ls <- c.Dynamite.UseLocalMasterServer
			}
			return
		}

		cl := http.DefaultClient
		u := "http://" + uiAddress
		if !c.Dynamite.DocsRead {
			u = "http://" + uiAddress + "/docs"
		}
	HSLoop:
		for {
			time.Sleep(time.Second * 1)
			resp, err := cl.Get(u)
			if err != nil {
				slog.Warn("healthcheck", "error", err.Error())
			}

			if resp == nil {
				continue
			}

			if resp.StatusCode == http.StatusOK {
				slog.Info(fmt.Sprintf("Opening %s in browser", u))
				if err = util.OpenURL(u); err != nil {
					slog.Error("Cannot open Web UI in browser", "error", err.Error())
					slog.Error(fmt.Sprintf("Open %s in a browser yourself to continue. On a Steam Deck, use Desktop Mode.", u))
				}
				break HSLoop
			}
		}
	}(&conf, StartLocalServer)

	if installNow {
		slog.Info("Installing now")
		handlers.StartInstallChan <- true
		select {}
	} else {
		slog.Info("Starting Web UI", "address", uiAddress)
		webui.Run(uiListener, &conf)
		slog.Info("Web UI stopped")
	}
}
