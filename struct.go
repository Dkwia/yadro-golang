package main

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
