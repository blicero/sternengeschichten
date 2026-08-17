// /home/krylon/go/src/github.com/blicero/sternengeschichten/main.go
// -*- mode: go; coding: utf-8; -*-
// Created on 17. 08. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-08-17 15:08:47 krylon>

package main

import (
	"fmt"
	"os"

	"github.com/blicero/sternengeschichten/catcher"
	"github.com/blicero/sternengeschichten/common"
	"github.com/blicero/sternengeschichten/model"
)

func main() {
	fmt.Printf("%s %s\n",
		common.AppName,
		common.Version)

	var (
		err         error
		c           *catcher.Catcher
		feedContent string
		episodes    []model.Episode
	)

	if c, err = catcher.Create(); err != nil {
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

} // func main()
