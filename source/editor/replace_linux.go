package main

import "os"

func replaceINI(from, to string) error { return os.Rename(from, to) }
