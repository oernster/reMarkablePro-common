package shots

import (
	"slices"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/ui/scrawl"
)

// Entries keeps what a reader writes down for as long as the pictures are drawn; Err is why it does not,
// ReadErr why what was there cannot be read.
type Entries struct {
	All          []record.Entry
	Err, ReadErr error
}

func (e *Entries) Read() ([]record.Entry, error) { return slices.Clone(e.All), e.ReadErr }
func (e *Entries) Highest() int                  { return 0 }
func (e *Entries) Write(all []record.Entry) error {
	if e.Err == nil {
		e.All = slices.Clone(all)
	}
	return e.Err
}

// Copies are those the pictures of a copy show, by their days; In is the folder they are said to be in.
type Copies struct {
	In   string
	Kept map[string][]record.Entry
	Bad  *diary.Broken // what every one of them is, where it is not nil
}

// Where is the folder.
func (c *Copies) Where() string { return c.In }

func (c *Copies) Write(day dates.Date, all []record.Entry, _ []diary.Table) error {
	if c.Kept == nil {
		c.Kept = map[string][]record.Entry{}
	}
	c.Kept[day.Format(diary.DayFolder)] = slices.Clone(all)
	return nil
}

// Days are the days of the copies, the latest first.
func (c *Copies) Days() (out []string, err error) {
	for day := range c.Kept {
		out = append(out, day)
	}
	slices.Sort(out)
	slices.Reverse(out)
	return out, nil
}

func (c *Copies) Read(day string) ([]record.Entry, *diary.Broken) {
	if c.Bad != nil {
		return nil, c.Bad
	}
	return c.Kept[day], nil
}

// ByHand is some lines as a pen wrote them.
func ByHand(lines ...string) ink.Words {
	const left, width = 30, 5
	size, first, step := 4.2, 118., 140. // as the lines of a large box are ruled
	if len(lines) == 2 {
		size, first, step = 3.4, 70, 80 // in a small one
	}
	var out []ink.Stroke
	for i, words := range lines {
		of, _ := scrawl.Lines(words)
		for _, line := range of {
			at := make([]ink.Point, len(line))
			for k, p := range line {
				at[k] = ink.Point{X: left + p[0]*size, Y: first + float64(i)*step + p[1]*size, W: width}
			}
			out = append(out, ink.Drawn(ink.Ballpoint, ink.Black, at))
		}
	}
	return ink.Words{Strokes: ink.Settled(out)}
}
