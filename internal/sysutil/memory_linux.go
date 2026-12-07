package sysutil

import "runtime/debug"

func TrimGoMemory()      { debug.FreeOSMemory() }
func TrimProcessMemory() { debug.FreeOSMemory() }
