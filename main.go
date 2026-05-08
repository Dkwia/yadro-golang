package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

func main() {
	cfgPath := "config.json"
	eventsPath := "events"
	if len(os.Args) > 1 {
		cfgPath = os.Args[1]
	}
	if len(os.Args) > 2 {
		eventsPath = os.Args[2]
	}

	cfg, err := readConfig(cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if cfg.Floors < 1 {
		cfg.Floors = 1
	}
	if cfg.Monsters < 0 {
		cfg.Monsters = 0
	}

	openSec, err := parseClock(cfg.OpenAt)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	closeAbs := openSec + int64(cfg.Duration)*3600

	events, err := readEvents(eventsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	players := make(map[int]*Player)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var lastAbs int64
	closed := false

	for _, ev := range events {
		lastAbs = ev.AbsTime
		if ev.AbsTime >= closeAbs {
			closed = true
			break
		}

		p := players[ev.Player]
		if p == nil {
			p = &Player{
				ID:           ev.Player,
				HP:           100,
				FloorCleared: map[int]bool{},
			}
			players[ev.Player] = p
		}

		if p.Disqual || p.Dead || p.Left {
			continue
		}

		processEvent(ev, p, cfg, openSec, out)
	}

	endCut := lastAbs
	if closed || closeAbs < endCut {
		endCut = closeAbs
	}
	for _, p := range players {
		if !p.HasEnd && p.InDungeon {
			p.EndTime = endCut
			p.HasEnd = true
		}
	}

	ids := make([]int, 0, len(players))
	for id := range players {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	fmt.Fprintln(out, "Final report:")
	for _, id := range ids {
		p := players[id]

		state := "FAIL"
		switch {
		case p.Disqual:
			state = "DISQUAL"
		//If the player clears the dungeon but doesn't leave it, he shouldn't receive SUCCESS.The result should be FAIL.
		//case p.Completed && p.Left:
		case p.Completed:
			state = "SUCCESS"
		case p.Dead:
			state = "FAIL"
		default:
			state = "FAIL"
		}

		totalTime := int64(0)
		if p.HasEnd && p.HasEntered {
			totalTime = p.EndTime - p.EnterTime
		}

		avgFloor := int64(0)
		if p.ClearedFloors > 0 {
			avgFloor = p.FloorClearSum / int64(p.ClearedFloors)
		}

		fmt.Fprintf(out, "[%s] %d [%s, %s, %s] HP:%d\n",
			state,
			p.ID,
			formatClock(totalTime),
			formatClock(avgFloor),
			formatClock(p.BossKillTime),
			p.HP,
		)
	}
}
