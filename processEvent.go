package main

import (
	"bufio"
	"strconv"
)

func processEvent(ev Event, p *Player, cfg Config, openSec int64, out *bufio.Writer) {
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
			return
		}
		if p.InDungeon {
			printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
			return
		}
		if ev.AbsTime < openSec {
			printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
			return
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
			return
		}
		if !p.InDungeon || p.CurrentFloor == cfg.Floors {
			printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
			return
		}
		if p.MonstersLeft <= 0 {
			printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
			return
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
			return
		}
		if !p.InDungeon || p.CurrentFloor == cfg.Floors {
			printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
			return
		}
		if !p.FloorCleared[p.CurrentFloor] {
			printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
			return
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
			return
		}
		if !p.InDungeon || p.CurrentFloor <= 1 {
			printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
			return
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
			return
		}
		if !p.InDungeon || p.CurrentFloor != cfg.Floors {
			printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
			return
		}
		if p.BossEntered {
			printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
			return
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
			return
		}
		if !p.InDungeon || p.CurrentFloor != cfg.Floors || !p.BossEntered {
			printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
			return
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
			return
		}
		if !p.InDungeon {
			printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
			return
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
			return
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
			return
		}
		if !p.InDungeon {
			printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
			return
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
			return
		}
		if !p.InDungeon {
			printLine(out, ev.AbsTime, "Player [%d] makes imposible move [%d]", p.ID, ev.ID)
			return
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
