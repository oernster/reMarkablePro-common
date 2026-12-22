// Package awake keeps the tablet from sleeping while an app has work under way
// and wakes it when work falls due. Left alone, it sleeps within seconds of the
// last touch and every program on it stops until something wakes it (measured
// 2026-12-22).
package awake

import (
	"fmt"
	"os"
	"sync"
	"time"

	"remarkablepro-common/application/logging"
)

const (
	// Length is how long the tablet is asked to stay awake at a time. The
	// kernel ends it by itself, so an app that dies cannot run the battery
	// down.
	Length = 30 * time.Second
	// Renew is how often it is asked again while a hold lasts. The rest of
	// the last Length outlives the hold, which leaves time to draw the result.
	Renew = 10 * time.Second
	// lockFile is where the kernel takes "name nanoseconds".
	lockFile = "/sys/power/wake_lock"
)

// Keeper holds the tablet awake under one name.
type Keeper struct {
	name  string
	write func(line string) error
	after func(time.Duration) <-chan time.Time
	alarm func(d time.Duration, woke func()) error
	log   logging.Logger

	mu     sync.Mutex
	holds  int
	stop   chan struct{}
	failed bool
}

// New is a keeper for the app called name, which holds no spaces.
func New(name string, log logging.Logger) *Keeper {
	return &Keeper{name: name, write: ask, after: time.After, alarm: alarm, log: log}
}

func ask(line string) error {
	f, err := os.OpenFile(lockFile, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(line)
	return err
}

// Hold keeps the tablet awake until release is called. Holds may overlap: it
// may sleep once every one is released.
func (k *Keeper) Hold() (release func()) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.holds++; k.holds == 1 {
		k.stop = make(chan struct{})
		k.ask()
		go k.renew(k.stop)
	}
	return sync.OnceFunc(func() {
		k.mu.Lock()
		defer k.mu.Unlock()
		if k.holds--; k.holds == 0 {
			close(k.stop)
		}
	})
}

func (k *Keeper) renew(stop <-chan struct{}) {
	for {
		select {
		case <-stop:
			return
		case <-k.after(Renew):
			k.mu.Lock()
			k.ask()
			k.mu.Unlock()
		}
	}
}

// After is time.After for a tablet that sleeps: it wakes the tablet once d has
// passed, sleep included, then keeps it awake for a Length so that what fell
// due can take a hold of its own. time.After stands still during sleep. A
// tablet whose timer cannot be set waits as time.After does.
func (k *Keeper) After(d time.Duration) <-chan time.Time {
	due := make(chan time.Time, 1)
	if d <= 0 {
		due <- time.Now()
		return due
	}
	go func() {
		if err := k.alarm(d, k.stir); err != nil {
			k.mu.Lock()
			k.say("a timer that wakes the tablet", err)
			k.mu.Unlock()
			<-k.after(d)
		}
		due <- time.Now()
	}()
	return due
}

func (k *Keeper) stir() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.ask()
}

// ask asks for another Length. A tablet that cannot be asked works on, asleep
// part of the time.
func (k *Keeper) ask() {
	if err := k.write(fmt.Sprintf("%s %d", k.name, Length.Nanoseconds())); err != nil {
		k.say("keeping the tablet awake", err)
	}
}

// say logs the first failure only: the others would say the same.
func (k *Keeper) say(what string, err error) {
	if !k.failed {
		k.failed = true
		k.log.Printf("%s: %v", what, err)
	}
}
