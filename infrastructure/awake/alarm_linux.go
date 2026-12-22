package awake

import (
	"errors"
	"fmt"
	"time"

	"golang.org/x/sys/unix"
)

// alarm waits for d, asleep or not: the tablet's clock chip wakes it when the
// time comes. It calls woke before the tablet may sleep again, which is what
// EPOLLWAKEUP is for: without it the tablet can be asleep again before this
// program has run at all.
func alarm(d time.Duration, woke func()) error {
	timer, err := unix.TimerfdCreate(unix.CLOCK_BOOTTIME_ALARM, unix.TFD_CLOEXEC|unix.TFD_NONBLOCK)
	if err != nil {
		return fmt.Errorf("making the timer: %w", err)
	}
	defer unix.Close(timer)
	once := unix.ItimerSpec{Value: unix.NsecToTimespec(d.Nanoseconds())}
	if err := unix.TimerfdSettime(timer, 0, &once, nil); err != nil {
		return fmt.Errorf("setting the timer: %w", err)
	}
	poll, err := unix.EpollCreate1(unix.EPOLL_CLOEXEC)
	if err != nil {
		return fmt.Errorf("making the poll: %w", err)
	}
	defer unix.Close(poll)
	due := unix.EpollEvent{Events: unix.EPOLLIN | unix.EPOLLWAKEUP, Fd: int32(timer)}
	if err := unix.EpollCtl(poll, unix.EPOLL_CTL_ADD, timer, &due); err != nil {
		return fmt.Errorf("polling the timer: %w", err)
	}
	for {
		_, err := unix.EpollWait(poll, make([]unix.EpollEvent, 1), -1)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return fmt.Errorf("waiting for the timer: %w", err)
		}
		woke()
		return nil
	}
}
