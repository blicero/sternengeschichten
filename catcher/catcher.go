// /home/krylon/go/src/github.com/blicero/sternengeschichten/catcher/catcher.go
// -*- mode: go; coding: utf-8; -*-
// Created on 17. 08. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-08-22 15:11:16 krylon>

// Package catcher handles fetching the Podcast RSS feed as well as
// the episodes.
package catcher

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/blicero/krylib"
	"github.com/blicero/sternengeschichten/common"
	"github.com/blicero/sternengeschichten/logdomain"
	"github.com/blicero/sternengeschichten/model"
	"github.com/mmcdole/gofeed"
)

// Sternengeschichten Folge 716: Kallisto - Sprungbrett ins äußere Sonnensystem
var titlePat = regexp.MustCompile(`^Sternengeschichten Folge (\d+)(?: -|:) (.*)`)

var suffixPat = regexp.MustCompile(`[.](\w+)$`)

// Catcher handles fetching the Podcast feed and the invididual episodes.
type Catcher struct {
	log       *log.Logger
	client    *http.Client
	parser    *gofeed.Parser
	workerCnt int
	bitrate   int
	mediaType string
	deleteOld bool
}

// Create creates (duh!) and returns a fresh Catcher.
func Create(cnt, bitrate int, mtype string, delete bool) (*Catcher, error) {
	var (
		err error
		c   = &Catcher{
			workerCnt: cnt,
			bitrate:   bitrate,
			mediaType: mtype,
			deleteOld: delete,
			parser:    gofeed.NewParser(),
			client: &http.Client{
				Timeout: common.HTTPTimeout,
			},
		}
	)

	if c.log, err = common.GetLogger(logdomain.Catcher); err != nil {
		return nil, err
	}

	return c, nil
} // func Create() (*Catcher, error)

// CatchFeed attempts to fetch the RSS feed and returns - if successful -
// the raw XML content of the feed.
func (c *Catcher) CatchFeed(url string) (string, error) {
	var (
		err error
		res *http.Response
	)

	if url == "" {
		url = common.FeedURL
	}

	if res, err = c.client.Get(url); err != nil {
		c.log.Printf("[ERROR] Failed to fetch %s: %s\n",
			url,
			err.Error())
		return "", err
	} else if res == nil {
		err = fmt.Errorf(
			"client.Get(%q) did not return an error, but the response was nil",
			url)
		c.log.Printf("[ERROR] %s\n",
			err.Error())
		return "", err
	}

	defer res.Body.Close() // nolint: errcheck

	if res.StatusCode != 200 {
		err = fmt.Errorf("unexpected HTTP status code %s",
			res.Status)
		c.log.Printf("[ERROR] %s\n",
			err.Error())
		return "", err
	}

	var content []byte

	if content, err = io.ReadAll(res.Body); err != nil {
		c.log.Printf("[ERROR] Failed to read HTTP response: %s\n",
			err.Error())
		return "", err
	}

	return string(content), nil
} // func (c *Catcher) CatchFeed() (string, error)

// ParseFeed attempts to parse the string as XML content from the feed
// and - if successful - returns a slice of Episodes.
func (c *Catcher) ParseFeed(content string) ([]model.Episode, error) {
	var (
		err      error
		feed     *gofeed.Feed
		episodes []model.Episode
	)

	if feed, err = c.parser.ParseString(content); err != nil {
		c.log.Printf("[ERROR] Failed to parse feed: %s\n",
			err.Error())
		return nil, err
	}

	episodes = make([]model.Episode, 0, len(feed.Items))

	for _, item := range feed.Items {
		if len(item.Enclosures) == 0 {
			c.log.Printf("[DEBUG] Did not find Enclosures for %q\n",
				item.Title)
			continue
		}

		var (
			ep = model.Episode{
				URL:         item.Enclosures[0].URL,
				MediaType:   item.Enclosures[0].Type,
				Title:       item.Title,
				Description: item.Description,
			}
			match = titlePat.FindStringSubmatch(item.Title)
		)

		if len(match) == 0 {
			c.log.Printf("[ERROR] Cannot parse episode title: %s\n",
				item.Title)
		} else if ep.EpisodeNo, err = strconv.ParseInt(match[1], 10, 64); err != nil {
			c.log.Printf("[ERROR] Cannot parse episode number %q: %s\n",
				match[1],
				err.Error())
		} else if ep.Size, err = strconv.ParseInt(
			item.Enclosures[0].Length,
			10,
			64); err != nil {
			c.log.Printf("[ERROR] Cannot episode size %q: %s\n",
				item.Enclosures[0].Length,
				err.Error())
			continue
		}

		if item.UpdatedParsed != nil {
			ep.Date = *item.UpdatedParsed
		} else if item.PublishedParsed != nil {
			ep.Date = *item.PublishedParsed
		} else {
			ep.Date = time.Now()
		}

		episodes = append(episodes, ep)
	}

	return episodes, nil
} // func (c *Catcher) ParseFeed(content string) ([]model.Episode, error)

// ProcessFeed downloads up to cnt episodes (all if -1) one by one, and
// begins converting the finished ones to opus.
func (c *Catcher) ProcessFeed(episodes []model.Episode, cnt int) error {
	var (
		err              error
		wg               sync.WaitGroup
		fetchQ, convertQ chan model.Episode
	)

	fetchQ = make(chan model.Episode)
	convertQ = make(chan model.Episode, c.workerCnt)

	wg.Go(func() { c.fetchLoop(fetchQ, convertQ) })
	for i := range c.workerCnt {
		wg.Go(func() { c.convertLoop(i+1, convertQ) })
	}

	for idx, ep := range episodes {
		if cnt != -1 && idx < cnt {
			fetchQ <- ep
		}
	}

	close(fetchQ)

	c.log.Printf("[DEBUG] Waiting for workers to finish.\n")
	wg.Wait()

	return err
} // func (c *Catcher) ProcessFeed(episodes []model.Episode) error

func (c *Catcher) fetchLoop(fetchQ <-chan model.Episode, convQ chan<- model.Episode) {
	c.log.Println("[DEBUG] fetchLoop starting up...")
	defer c.log.Println("[DEBUG] fetchLoop is quitting...")

	defer close(convQ)

	for ep := range fetchQ {
		if err := c.FetchEpisode(&ep); err != nil {
			c.log.Printf("[ERROR] Failed to download episode %s: %s\n",
				ep.Title,
				err.Error())
		} else {
			convQ <- ep
		}
	}
} // func (c *Catcher) fetchLoop(epQ <-chan model.Episode)

func (c *Catcher) convertLoop(id int, convQ <-chan model.Episode) {
	c.log.Printf("[DEBUG] converter#%d starting up...\n", id)
	defer c.log.Printf("[DEBUG] converter#%d is quitting...\n", id)

	for ep := range convQ {
		var err error
		if err = c.ConvertEpisode(
			&ep,
			c.mediaType,
			c.bitrate,
			c.deleteOld); err != nil {
			c.log.Printf("[ERROR] Failed to convert episode %s: %s\n",
				ep.Title,
				err.Error())
		}
	}
} // func (c *Catcher) convertLoop(id int, convQ <-chan model.Episode)

// FetchEpisode attempts to download a single Episode.
func (c *Catcher) FetchEpisode(ep *model.Episode) error {
	var (
		err            error
		res            *http.Response
		filename, path string
		fh             *os.File
		byteCnt        int64
	)

	filename = ep.FileName()
	path = filepath.Join(common.FeedDir, filename)

	if fh, err = os.Create(path); err != nil {
		c.log.Printf("[ERROR] Cannot create file %q: %s\n",
			path,
			err.Error())
		return err
	}

	defer fh.Close() // nolint: errcheck

	if res, err = http.Get(ep.URL); err != nil {
		c.log.Printf("[ERROR] Failed to request episode %q: %s\n",
			ep.Title,
			err.Error())
		return err
	} else if res == nil {
		err = fmt.Errorf("request for %s did not return a Response",
			ep.URL)
		c.log.Printf("[CANTHAPPEN] %s\n",
			err.Error())
		return err
	}

	defer res.Body.Close() // nolint: errcheck

	if byteCnt, err = io.Copy(fh, res.Body); err != nil {
		c.log.Printf("[ERROR] Failed to download episode %q: %s\n",
			ep.Title,
			err.Error())
		defer os.Remove(path) // nolint: errcheck
		return err
	}

	ep.LocalPath = path
	c.log.Printf("[TRACE] Successfully downloaded episode %q, %s transferred.\n",
		ep.Title,
		krylib.FmtBytes(byteCnt))
	return nil
} // func (c *Catcher) FetchEpisode(ep *model.Episode) error

// ConvertEpisode converts a downloaded Episode to a different audio format.
func (c *Catcher) ConvertEpisode(ep *model.Episode, mediaType string, bitrate int, delete bool) error {
	var (
		err                      error
		pathOld, pathNew, suffix string
		ok                       bool
		spell                    []string
	)

	c.log.Printf("[DEBUG] Convert Episode %s to %s\n",
		ep.Title,
		mediaType)

	// example command line:
	// nice ffmpeg -i "Sternengeschichten Folge 713: Lemuria und das Auf und Ab der Kontinente.mp3" -b:a 64k "Sternengeschichten Folge 713: Lemuria und das Auf und Ab der Kontinente.opus"

	if suffix, ok = model.SuffixTable[mediaType]; !ok {
		err = fmt.Errorf("cannot find a suffix for %s", mediaType)
		c.log.Printf("[ERROR] %s\n", err.Error())
		return err
	}

	pathOld = ep.LocalPath
	pathNew = suffixPat.ReplaceAllString(pathOld, "."+suffix)

	c.log.Printf("[DEBUG] Convert %s to %s\n",
		pathOld,
		pathNew)

	spell = []string{
		"nice",
		"ffmpeg",
		"-i",
		pathOld,
		"-b:a",
		fmt.Sprintf("%dk", bitrate),
		pathNew,
	}

	var cmd = exec.Command(spell[0], spell[1:]...)

	if err = cmd.Run(); err != nil {
		c.log.Printf("[ERROR] Conversion failed: %s\n",
			err.Error())
		return err
	}

	ep.LocalPath = pathNew
	ep.MediaType = mediaType

	if delete {
		if err = os.Remove(pathOld); err != nil {
			c.log.Printf("[ERROR] Cannot remove old file %s: %s\n",
				pathOld,
				err.Error())
			return err
		}
	}

	return nil
} // func (c *Catcher) ConvertEpisode(ep *model.Episode, mediaType string) error
