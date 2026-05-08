package main

type Config struct {
	Floors   int    `json:"Floors"`
	Monsters int    `json:"Monsters"`
	OpenAt   string `json:"OpenAt"`
	Duration int    `json:"Duration"`
}

type Event struct {
	AbsTime int64
	Player  int
	ID      int
	Extra   string
}

type Player struct {
	ID int

	Registered bool
	InDungeon  bool
	Disqual    bool
	Dead       bool
	Left       bool
	Completed  bool

	HP int

	EnterTime  int64
	HasEntered bool
	EndTime    int64
	HasEnd     bool

	CurrentFloor   int
	BossEntered    bool
	BossEntryTime  int64
	FloorEntryTime int64
	MonstersLeft   int

	ClearedFloors int
	FloorClearSum int64
	BossKillTime  int64

	FloorCleared map[int]bool
}

type timeTracker struct {
	day     int64
	prevRaw int64
	seen    bool
}
