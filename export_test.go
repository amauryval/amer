package amer

import "github.com/amauryval/amer/internal/disk"

func SetFreeSpace(a *App, reading disk.Reading) {
	a.freeSpace = reading
}
