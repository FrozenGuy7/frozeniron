package masterserver

import (
	"frozeniron/util"
	"log/slog"
	"net"

	"github.com/unknown321/fuse/playerresource"
	"github.com/unknown321/fuse/server"
	"github.com/unknown321/fuse/sessionmanager"
)

const DefaultClientAddress = "http://127.0.0.1:6667/tppstm/gate"
const baseURL = "http://127.0.0.1:6667/"
const listenAddress = "127.0.0.1:6667"
const platform = "tppstm"

const dsnURI = "./dynamite/dynamite.dat"

func Run() {
	slog.Info("Starting master server")

	// fuse only logs a failed listen and the game then can't connect; check the port first and say why. The DLL has
	// this address built in, so there is no other port to fall back to.
	ln, err := net.Listen("tcp", listenAddress)
	if err != nil {
		slog.Error("Local master server cannot listen, co-op won't connect", "address", listenAddress, "error", err.Error())
		if util.IsPortReserved(err) {
			slog.Error(util.ReservedPortHelp)
		} else {
			slog.Error("Another program uses this port, probably a frozeniron installer that is already running. Close it and start the installer again.")
		}
		return
	}
	_ = ln.Close()

	bonus := sessionmanager.SignupBonus{
		GMP: 25_000_000,
		Resources: playerresource.PlayerResource{
			Raw: playerresource.Raw{
				Fuel:          500_000,
				Bio:           500_000,
				CommonMetal:   500_000,
				MinorMetal:    500_000,
				PreciousMetal: 500_000,
			},
			Processed: playerresource.Processed{
				Fuel:          500_000,
				Bio:           500_000,
				CommonMetal:   500_000,
				MinorMetal:    500_000,
				PreciousMetal: 500_000,
			},
			Plants: playerresource.Plants{
				Wormwood:          10_000,
				BlackCarrot:       10_000,
				GoldenCrescent:    10_000,
				Tarragon:          10_000,
				AfricanPeach:      10_000,
				DigitalisPurpurea: 10_000,
				DigitalisLutea:    10_000,
				Haoma:             10_000,
			},
			Vehicles: playerresource.Vehicles{
				ZaAZS84:       100,
				APET41LV:      100,
				ZiGRA6T:       100,
				Boar53CT:      100,
				ZhukBr3:       100,
				StoutIfvSc:    100,
				ZhukRsZo:      100,
				StoutIfvFs:    100,
				TT77Nosorog:   100,
				M84AMagloader: 100,
			},
			WalkerGears: playerresource.WalkerGears{
				WGPP:        50,
				CCCPWGTypeC: 50,
				CCCPWGTypeA: 50,
				CFAWGTypeC:  50,
				CFAWGTypeA:  50,
			},
			Nuclear: playerresource.Nuclear{
				Weapon: 10,
				Waste:  10,
			},
			Parasites: playerresource.Parasites{
				Mist:       20,
				Camouflage: 20,
				Armor:      20,
			},
			Mystery01: 0,
			Placed: playerresource.Placed{
				VolgaK12:     100,
				HMG3Wingate:  100,
				M2A304Mortar: 100,
				Zhizdra45:    100,
				M276AAGGun:   100,
			},
			Mystery02: [7]int{},
			Unused:    [13]int{},
		},
	}

	go server.Start(baseURL, listenAddress, platform, false, false, dsnURI, bonus)
}
