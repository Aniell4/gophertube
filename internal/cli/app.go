package cli

import (
	"errors"

	"github.com/krishnassh/gophertube/internal/services"
	"github.com/urfave/cli/v3"
)

// app holds the parsed command so screens can read settings from one place.
type app struct {
	cmd     *cli.Command
	account *services.Account // loaded on first use of an account feed
}

func (a *app) searchLimit() int      { return int(a.cmd.Int(FlagSearchLimit)) }
func (a *app) quality() string       { return a.cmd.String(FlagQuality) }
func (a *app) downloadsPath() string { return a.cmd.String(FlagDownloadsPath) }
func (a *app) fullscreen() bool      { return a.cmd.Bool(FlagFullscreen) }
func (a *app) markWatched() bool     { return a.cmd.Bool(FlagMarkWatched) }

// cookiesFile is the expanded path of the cookies file, "" when signed-in
// browsing is not configured.
func (a *app) cookiesFile() string { return expandPath(a.cmd.String(FlagCookiesFile)) }

// run shows the main menu and dispatches to the chosen screen until the user
// quits. A screen returning nil or errBack goes back to the menu, errQuit
// leaves the program, and any other error is shown without ending the session.
func (a *app) run() error {
	screens := map[string]func() error{
		"Search YouTube":   a.youtubeScreen,
		"Search Downloads": a.downloadsScreen,
		"Settings":         a.settingsScreen,
	}
	menu := []string{"Search YouTube"}
	if a.cookiesFile() != "" { // account feeds only show up once cookies are set
		for _, kind := range services.FeedKinds {
			screens[string(kind)] = func() error { return a.feedScreen(kind) }
			menu = append(menu, string(kind))
		}
	}
	menu = append(menu, "Search Downloads", "Settings", "Quit")

	for {
		choice, err := pick("Select mode", menu, "")
		if err != nil {
			if errors.Is(err, errBack) || errors.Is(err, errQuit) {
				return nil
			}
			return err
		}
		screen, ok := screens[choice]
		if !ok { // Quit
			return nil
		}
		switch err := screen(); {
		case err == nil, errors.Is(err, errBack):
		case errors.Is(err, errQuit):
			return nil
		default:
			showError(err)
		}
	}
}
