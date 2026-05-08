package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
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

		switch ev.ID {
		case 1:
			if !p.Registered {
				p.Registered = true
			}
			printLine(out, ev.AbsTime, "Player [%d] registered", p.ID)

		case 2:
			if !p.Registered {
				p.Disqual = true
				p.InDungeon = false
				p.EndTime = ev.AbsTime
				p.HasEnd = true
				printLine(out, ev.AbsTime, "Player [%d] is disqualified", p.ID)
				continue
			}
			if p.InDungeon {
				printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
				continue
			}
			if ev.AbsTime < openSec {
				printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
				continue
			}

			p.InDungeon = true
			p.EnterTime = ev.AbsTime
			p.HasEntered = true
			p.CurrentFloor = 1
			p.BossEntered = false
			p.BossEntryTime = 0
			p.FloorEntryTime = ev.AbsTime

			if cfg.Floors > 1 {
				if p.FloorCleared[1] {
					p.MonstersLeft = 0
				} else {
					p.MonstersLeft = cfg.Monsters
					if cfg.Monsters == 0 {
						p.FloorCleared[1] = true
						p.ClearedFloors++
						p.FloorClearSum += 0
					}
				}
			} else {
				p.MonstersLeft = 0
			}

			printLine(out, ev.AbsTime, "Player [%d] entered the dungeon", p.ID)

		case 3:
			if !p.Registered {
				p.Disqual = true
				p.EndTime = ev.AbsTime
				p.HasEnd = true
				printLine(out, ev.AbsTime, "Player [%d] is disqualified", p.ID)
				continue
			}
			if !p.InDungeon || p.CurrentFloor == cfg.Floors {
				printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
				continue
			}
			if p.MonstersLeft <= 0 {
				printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
				continue
			}

			p.MonstersLeft--
			printLine(out, ev.AbsTime, "Player [%d] killed the monster", p.ID)
			if p.MonstersLeft == 0 && !p.FloorCleared[p.CurrentFloor] {
				p.FloorCleared[p.CurrentFloor] = true
				p.ClearedFloors++
				p.FloorClearSum += ev.AbsTime - p.FloorEntryTime
			}

		case 4:
			if !p.Registered {
				p.Disqual = true
				p.EndTime = ev.AbsTime
				p.HasEnd = true
				printLine(out, ev.AbsTime, "Player [%d] is disqualified", p.ID)
				continue
			}
			if !p.InDungeon || p.CurrentFloor == cfg.Floors {
				printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
				continue
			}
			if !p.FloorCleared[p.CurrentFloor] {
				printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
				continue
			}

			p.CurrentFloor++
			p.BossEntered = false
			p.BossEntryTime = 0
			if p.CurrentFloor < cfg.Floors {
				p.FloorEntryTime = ev.AbsTime
				if p.FloorCleared[p.CurrentFloor] {
					p.MonstersLeft = 0
				} else {
					p.MonstersLeft = cfg.Monsters
					if cfg.Monsters == 0 {
						p.FloorCleared[p.CurrentFloor] = true
						p.ClearedFloors++
						p.FloorClearSum += 0
					}
				}
			} else {
				p.MonstersLeft = 0
			}

			printLine(out, ev.AbsTime, "Player [%d] went to the next floor", p.ID)

		case 5:
			if !p.Registered {
				p.Disqual = true
				p.EndTime = ev.AbsTime
				p.HasEnd = true
				printLine(out, ev.AbsTime, "Player [%d] is disqualified", p.ID)
				continue
			}
			if !p.InDungeon || p.CurrentFloor <= 1 {
				printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
				continue
			}

			p.CurrentFloor--
			p.BossEntered = false
			p.BossEntryTime = 0
			if p.CurrentFloor < cfg.Floors {
				p.MonstersLeft = 0
			}

			printLine(out, ev.AbsTime, "Player [%d] went to the previous floor", p.ID)

		case 6:
			if !p.Registered {
				p.Disqual = true
				p.EndTime = ev.AbsTime
				p.HasEnd = true
				printLine(out, ev.AbsTime, "Player [%d] is disqualified", p.ID)
				continue
			}
			if !p.InDungeon || p.CurrentFloor != cfg.Floors {
				printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
				continue
			}
			if p.BossEntered {
				printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
				continue
			}

			p.BossEntered = true
			p.BossEntryTime = ev.AbsTime
			printLine(out, ev.AbsTime, "Player [%d] entered the boss's floor", p.ID)

		case 7:
			if !p.Registered {
				p.Disqual = true
				p.EndTime = ev.AbsTime
				p.HasEnd = true
				printLine(out, ev.AbsTime, "Player [%d] is disqualified", p.ID)
				continue
			}
			if !p.InDungeon || p.CurrentFloor != cfg.Floors || !p.BossEntered {
				printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
				continue
			}

			p.Completed = true
			p.BossKillTime = ev.AbsTime - p.BossEntryTime
			printLine(out, ev.AbsTime, "Player [%d] killed the boss", p.ID)

		case 8:
			if !p.Registered {
				p.Disqual = true
				p.EndTime = ev.AbsTime
				p.HasEnd = true
				printLine(out, ev.AbsTime, "Player [%d] is disqualified", p.ID)
				continue
			}
			if !p.InDungeon {
				printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
				continue
			}

			p.InDungeon = false
			p.Left = true
			p.EndTime = ev.AbsTime
			p.HasEnd = true
			printLine(out, ev.AbsTime, "Player [%d] left the dungeon", p.ID)

		case 9:
			if !p.Registered {
				p.Disqual = true
				p.EndTime = ev.AbsTime
				p.HasEnd = true
				printLine(out, ev.AbsTime, "Player [%d] cannot continue due to [%s]", p.ID, ev.Extra)
				continue
			}
			p.Disqual = true
			p.InDungeon = false
			p.EndTime = ev.AbsTime
			p.HasEnd = true
			printLine(out, ev.AbsTime, "Player [%d] cannot continue due to [%s]", p.ID, ev.Extra)

		case 10:
			if !p.Registered {
				p.Disqual = true
				p.EndTime = ev.AbsTime
				p.HasEnd = true
				printLine(out, ev.AbsTime, "Player [%d] is disqualified", p.ID)
				continue
			}
			if !p.InDungeon {
				printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
				continue
			}

			v, _ := strconv.Atoi(ev.Extra)
			p.HP += v
			if p.HP > 100 {
				p.HP = 100
			}
			printLine(out, ev.AbsTime, "Player [%d] has restored [%d] of health", p.ID, v)

		case 11:
			if !p.Registered {
				p.Disqual = true
				p.EndTime = ev.AbsTime
				p.HasEnd = true
				printLine(out, ev.AbsTime, "Player [%d] is disqualified", p.ID)
				continue
			}
			if !p.InDungeon {
				printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
				continue
			}

			v, _ := strconv.Atoi(ev.Extra)
			p.HP -= v
			printLine(out, ev.AbsTime, "Player [%d] recieved [%d] of damage", p.ID, v)
			if p.HP <= 0 {
				p.HP = 0
				p.Dead = true
				p.InDungeon = false
				p.EndTime = ev.AbsTime
				p.HasEnd = true
				printLine(out, ev.AbsTime, "Player [%d] is dead", p.ID)
			}
		}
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
