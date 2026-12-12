package app

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

type x11Iterator struct {
	data             *uint32
	remaining, index int32
}

type x11API struct {
	connect                func(*byte, *int32) uintptr
	disconnect             func(uintptr)
	connectionError        func(uintptr) int32
	setup                  func(uintptr) uintptr
	roots                  func(uintptr) x11Iterator
	nextScreen             func(*x11Iterator)
	intern                 func(uintptr, uint8, uint16, string) uint32
	atomReply              func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer
	selection              func(uintptr, uint32) uint32
	selectionReply         func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer
	getProperty            func(uintptr, uint8, uint32, uint32, uint32, uint32, uint32) uint32
	propertyReply          func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer
	queryTree              func(uintptr, uint32) uint32
	treeReply              func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer
	attributes             func(uintptr, uint32) uint32
	attributesReply        func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer
	inputFocus             func(uintptr) uint32
	inputFocusReply        func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer
	translate              func(uintptr, uint32, uint32, int16, int16) uint32
	translateReply         func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer
	configure              func(uintptr, uint32, uint16, *uint32) uint32
	changeProperty         func(uintptr, uint8, uint32, uint32, uint32, uint8, uint32, *uint32) uint32
	deleteProperty         func(uintptr, uint32, uint32) uint32
	changeAttributes       func(uintptr, uint32, uint32, *uint32) uint32
	mapWindow, unmapWindow func(uintptr, uint32) uint32
	sendEvent              func(uintptr, uint8, uint32, uint32, *x11ClientEvent) uint32
	check                  func(uintptr, uint32) unsafe.Pointer
	free                   func(unsafe.Pointer)
}

var loadX11API = sync.OnceValues(func() (*x11API, error) {
	lib, err := purego.Dlopen("libxcb.so.1", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, err
	}
	api := new(x11API)
	for name, target := range map[string]any{
		"connect": &api.connect, "disconnect": &api.disconnect,
		"connection_has_error": &api.connectionError, "get_setup": &api.setup,
		"setup_roots_iterator": &api.roots, "screen_next": &api.nextScreen,
		"intern_atom": &api.intern, "intern_atom_reply": &api.atomReply,
		"get_selection_owner": &api.selection, "get_selection_owner_reply": &api.selectionReply,
		"get_property": &api.getProperty, "get_property_reply": &api.propertyReply,
		"query_tree": &api.queryTree, "query_tree_reply": &api.treeReply,
		"get_window_attributes": &api.attributes, "get_window_attributes_reply": &api.attributesReply,
		"get_input_focus": &api.inputFocus, "get_input_focus_reply": &api.inputFocusReply,
		"translate_coordinates": &api.translate, "translate_coordinates_reply": &api.translateReply,
		"configure_window_checked": &api.configure, "request_check": &api.check,
		"change_property_checked": &api.changeProperty, "change_window_attributes_checked": &api.changeAttributes,
		"delete_property_checked": &api.deleteProperty,
		"map_window_checked":      &api.mapWindow, "unmap_window_checked": &api.unmapWindow,
		"send_event_checked": &api.sendEvent,
	} {
		purego.RegisterLibFunc(target, lib, "xcb_"+name)
	}
	purego.RegisterLibFunc(&api.free, purego.RTLD_DEFAULT, "free")
	return api, nil
})

type wallpaperX11 struct {
	*x11API
	conn       uintptr
	root       uint32
	compositor uint32
}

func openWallpaperX11() (*wallpaperX11, error) {
	api, err := loadX11API()
	if err != nil {
		return nil, err
	}
	var screen int32
	conn := api.connect(nil, &screen)
	if conn == 0 {
		return nil, fmt.Errorf("could not open X11 connection")
	}
	fail := func() (*wallpaperX11, error) {
		api.disconnect(conn)
		return nil, fmt.Errorf("could not find the X11 screen")
	}
	if api.connectionError(conn) != 0 {
		return fail()
	}
	it := api.roots(api.setup(conn))
	for i := int32(0); i < screen && it.remaining > 0; i++ {
		api.nextScreen(&it)
	}
	if it.remaining == 0 || it.data == nil {
		return fail()
	}
	x := &wallpaperX11{x11API: api, conn: conn, root: *it.data}
	x.compositor = x.atom(fmt.Sprintf("_NET_WM_CM_S%d", screen))
	return x, nil
}
