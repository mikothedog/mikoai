package main

/*
#cgo pkg-config: glib-2.0
#include <glib.h>

static void set_program_name(void) {
	g_set_prgname("io.github.mikothedog.mikoai");
	// Keep Mesa's shader cache off disk for this app and its WebKit children.
	g_setenv("MESA_SHADER_CACHE_DISABLE", "true", TRUE);
}
*/
import "C"

func init() {
	// Set the program name before the webview initializes GTK's Wayland backend.
	C.set_program_name()
}
