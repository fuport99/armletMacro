
package main

import (
	"fmt"
	"syscall"
	"time"
)

var (
	user32          = syscall.NewLazyDLL("user32.dll")
	getAsyncKeyState = user32.NewProc("GetAsyncKeyState")
	keybdEvent       = user32.NewProc("keybd_event")
)

func pressed(key uintptr) bool {
	r, _, _ := getAsyncKeyState.Call(key)
	return r&0x8000 != 0
}

func tap(key byte) {
	keybdEvent.Call(uintptr(key), 0, 0, 0)
	time.Sleep(35 * time.Millisecond)
	keybdEvent.Call(uintptr(key), 0, 2, 0)
}

func main() {
	fmt.Println("Armlet Macro started")
	fmt.Println("F5 - toggle | ESC - exit")

	var last bool

	for {
		if pressed(0x1B) {
			break
		}

		down := pressed(0x74)

		if down && !last {
			tap(0x74)
			time.Sleep(35 * time.Millisecond)
			tap(0x74)
		}

		last = down
		time.Sleep(5 * time.Millisecond)
	}
}
