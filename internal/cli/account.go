package cli

import (
	"errors"

	"github.com/krishnassh/gophertube/internal/services"
	"github.com/krishnassh/gophertube/internal/types"
)

// signedIn returns the account behind the configured cookies file, reading
// the file the first time it is needed.
func (a *app) signedIn() (*services.Account, error) {
	if a.account != nil {
		return a.account, nil
	}
	path := a.cookiesFile()
	if path == "" {
		return nil, errors.New("no cookies_file configured")
	}
	acc, err := services.LoadAccount(path)
	if err != nil {
		return nil, err
	}
	a.account = acc
	return acc, nil
}

// feedScreen browses one of the signed-in feeds (subscriptions, watch later,
// history...). It behaves like search results: Enter picks, Tab loads more.
func (a *app) feedScreen(kind services.FeedKind) error {
	feed, err := a.openFeed(kind)
	if errors.Is(err, services.ErrNotSignedIn) {
		// The session went stale: take the browser's current one and try
		// again. Without a browser, at least re-read the file next time, in
		// case it was exported again while we were running.
		a.account = nil
		if ok, rerr := a.refreshCookies(); rerr != nil {
			return rerr
		} else if ok {
			feed, err = a.openFeed(kind)
		}
	}
	if err != nil {
		return err
	}
	if len(feed.Videos) == 0 {
		notify(S.Muted.Render("Nothing in " + string(kind) + "."))
		return nil
	}

	videos, cursor := feed.Videos, 0
	for {
		var idx int
		videos, idx, err = a.pickVideo(videos, cursor, func([]types.Video) ([]types.Video, error) {
			if !feed.HasMore() {
				return feed.Videos, nil
			}
			return feed.Videos, a.moreFeed(feed)
		})
		if err != nil {
			return err // Esc goes back to the main menu
		}
		cursor = idx

		if err := a.videoActions(videos[idx]); errors.Is(err, errQuit) {
			return err
		} else if err != nil && !errors.Is(err, errBack) {
			showError(err)
		}
	}
}

func (a *app) openFeed(kind services.FeedKind) (*services.Feed, error) {
	acc, err := a.signedIn()
	if err != nil {
		return nil, err
	}
	defer enterScreen()()
	defer quietInput()()
	printProgress("Loading "+string(kind), 0, 1)
	return acc.OpenFeed(kind, func(current, total int) {
		printProgress("Loading "+string(kind), current, total)
	})
}

func (a *app) moreFeed(feed *services.Feed) error {
	defer enterScreen()()
	defer quietInput()()
	_, err := feed.More(func(current, total int) {
		printProgress("Loading more", current, total)
	})
	return err
}
