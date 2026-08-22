// /home/krylon/go/src/github.com/blicero/sternengeschichten/main.go
// -*- mode: go; coding: utf-8; -*-
// Created on 17. 08. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-08-22 15:09:21 krylon>

package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/blicero/sternengeschichten/catcher"
	"github.com/blicero/sternengeschichten/common"
	"github.com/blicero/sternengeschichten/model"
)

const mediaType = "audio/opus"

func main() {
	fmt.Printf("%s %s, built on %s\n",
		common.AppName,
		common.Version,
		common.BuildStamp.Format(common.TimestampFormatMinute))

	const defaultMax = 10

	var (
		err                  error
		c                    *catcher.Catcher
		feedContent, baseDir string
		maxCnt, bitrate      int
		workerCnt            int
		deleteOld            bool
		episodes             []model.Episode
	)

	flag.IntVar(
		&workerCnt,
		"workers",
		runtime.NumCPU(),
		"The number of workers to run in parallel for converting episodes.",
	)
	flag.IntVar(
		&maxCnt,
		"maxcnt",
		defaultMax,
		"maximum number of episodes to download",
	)
	flag.IntVar(
		&bitrate,
		"bitrate",
		48,
		"the bitrate (in kilobit) to use when recoding the audio stream",
	)
	flag.StringVar(
		&baseDir,
		"basedir",
		common.BaseDir,
		"directory to store application-specific files",
	)
	flag.BoolVar(
		&deleteOld,
		"delete",
		false,
		"delete old episode after conversion",
	)

	flag.Parse()

	if baseDir != common.BaseDir {
		if err = common.SetBaseDir(baseDir); err != nil {
			fmt.Fprintf(
				os.Stderr,
				"Failed to set baseDir to %s: %s\n",
				baseDir,
				err.Error(),
			)
			os.Exit(1)
		}
	}

	if c, err = catcher.Create(workerCnt, bitrate, mediaType, deleteOld); err != nil {
		fmt.Fprintf(
			os.Stderr,
			"Failed to create PodCatcher: %s\n",
			err.Error(),
		)
		os.Exit(1)
	} else if feedContent, err = c.CatchFeed(common.FeedURL); err != nil {
		fmt.Fprintf(
			os.Stderr,
			"Failed to fetch RSS feed: %s\n",
			err.Error())
		os.Exit(2)
	} else if episodes, err = c.ParseFeed(feedContent); err != nil {
		fmt.Fprintf(
			os.Stderr,
			"Failed to parse RSS feed: %s\n",
			err.Error())
		os.Exit(3)
	}

	fmt.Printf("I got %d episodes to deal with\n",
		len(episodes))

	switch maxCnt {
	case -1:
		os.Exit(0)
	case 0:
		maxCnt = len(episodes)
	}

	fmt.Printf("Downloading up to %d episodes\n",
		maxCnt)

	if err = c.ProcessFeed(episodes, maxCnt); err != nil {
		fmt.Fprintf(
			os.Stderr,
			"Failed to process episodes: %s\n",
			err.Error(),
		)
		os.Exit(1)
	}

	// for _, ep := range episodes[:maxCnt] {
	// 	fmt.Printf("Downloading episode %d, %s\n",
	// 		ep.EpisodeNo,
	// 		ep.Title)

	// 	if err = c.FetchEpisode(&ep); err != nil {
	// 		fmt.Fprintf(
	// 			os.Stderr,
	// 			"Failed to download episode: %s\n",
	// 			err.Error(),
	// 		)
	// 	} else if err = c.ConvertEpisode(&ep, mediaType, bitrate, deleteOld); err != nil {
	// 		fmt.Fprintf(
	// 			os.Stderr,
	// 			"Failed to convert episode to opus: %s\n",
	// 			err.Error())
	// 		os.Exit(4)
	// 	}
	// }
} // func main()
