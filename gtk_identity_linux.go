package main

/*
#cgo pkg-config: glib-2.0
#include <glib.h>

static void set_program_name(void) {
	g_set_prgname("io.github.mikothedog.zen-ai");
}
*/
import "C"

func init() {
	// Set the program name before the webview initializes GTK's Wayland backend.
	C.set_program_name()
}
