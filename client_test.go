//go:build linux

package procctl

import (
	"testing"

	"golang.org/x/sys/unix"
)

// Owned must not read the region after Close unmapped it.
func TestOwnedAfterClose(t *testing.T) {
	mem, err := unix.Mmap(-1, 0, 4096, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_ANON|unix.MAP_PRIVATE)
	if err != nil {
		t.Fatal(err)
	}
	fds := make([]int, 2)
	if err := unix.Pipe(fds); err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fds[1])
	c := &Client{mem: mem, area: area{body: mem}, pidfd: fds[0], owned: true,
		opt: AttachOptions{OwnerID: 7}, done: make(chan struct{})}
	st64(&c.area.cb().Owner_id, 7)
	if !c.Owned() {
		t.Fatal("not owner before Close")
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if c.Owned() {
		t.Fatal("owner after Close")
	}
}
