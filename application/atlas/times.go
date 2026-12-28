package atlas

import "remarkablepro-common/domain/dates"

// TimeLine is one line of time: what it stands for, the years of what happened on it and
// whether it is the one chosen.
type TimeLine struct {
	Name  string
	Years []int
	On    bool
}

// Happened is something that happened, as a list has it. At is its place among all of them, Line
// that of its line of time, Others those of more lines it stands on; Sort is what sort of event it
// was.
type Happened struct {
	At, Line, Year           int
	Others                   []int
	Date, Sort, Label, Place string
}

// Times are what happened, in order, under their lines of time. Chosen is the row of the one last
// looked at, else of the next one listed, else the last.
type Times struct {
	Pace   dates.Pace
	Lines  []TimeLine
	Rows   []Happened
	Chosen int
}
