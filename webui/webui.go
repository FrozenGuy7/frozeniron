package webui

import (
	"errors"
	"fmt"
	"frozeniron/config"
	"frozeniron/util"
	"frozeniron/webui/handlers"
	"frozeniron/webui/static"
	"log/slog"
	"net"
	"net/http"
	"os"
)

// DefaultAddress is where the Web UI listens unless the config says otherwise.
const DefaultAddress = "127.0.0.1:8070"

// listen is net.Listen; tests replace it.
var listen = net.Listen

// Listen binds the Web UI address. It returns the error instead of exiting,
// so the caller can refuse to start anything else (such as a health check
// that opens the browser) when the port is already taken by another instance.
//
// When the OS refuses the port itself (Windows reserves port ranges for Hyper-V and WinNAT, and 8070 can fall in
// one), it binds a free port on the same host instead and logs why. The caller must open ln.Addr(), not address.
func Listen(address string) (net.Listener, error) {
	if address == "" {
		address = DefaultAddress
	}

	ln, err := listen("tcp", address)
	if err == nil || !util.IsPortReserved(err) {
		return ln, err
	}

	host, _, splitErr := net.SplitHostPort(address)
	if splitErr != nil {
		return nil, err
	}

	fallback, fallbackErr := listen("tcp", net.JoinHostPort(host, "0"))
	if fallbackErr != nil {
		return nil, err
	}

	slog.Warn("Web UI port refused by the system, using another port for this session",
		"wanted", address, "using", fallback.Addr().String(), "error", err.Error())
	slog.Warn(util.ReservedPortHelp)

	return fallback, nil
}

// Run serves the Web UI on a listener returned by Listen.
func Run(ln net.Listener, conf *config.Config) {
	var err error

	handlers.Init()

	mux := http.NewServeMux()
	srv := &http.Server{Handler: mux}
	handlers.Server = srv
	handlers.Config = conf
	handlers.Version = util.GetVersion()

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(static.FS))))

	mux.HandleFunc("/", handlers.Start)
	mux.HandleFunc("/stop", handlers.Stop)
	mux.HandleFunc("/save-config", handlers.Save)
	mux.HandleFunc("/docs", handlers.Docs)
	mux.HandleFunc("/missionlist", handlers.MissionList)
	mux.HandleFunc("/license", handlers.License)
	mux.HandleFunc("/status", handlers.Status)
	mux.HandleFunc("/healthcheck", func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusOK)
		return
	})

	if err = srv.Serve(ln); err != nil {
		if !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Web UI", "error", err.Error())
			slog.Error("Press Enter to exit.")
			var a []byte
			_, _ = fmt.Scanln(&a)
			os.Exit(1)
		}
	}
}
