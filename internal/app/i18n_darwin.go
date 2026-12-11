package app

/*
#include <CoreFoundation/CoreFoundation.h>
#cgo LDFLAGS: -framework CoreFoundation
static Boolean copyLanguage(CFArrayRef list, CFIndex index, char *out, CFIndex size) {
	return CFStringGetCString((CFStringRef)CFArrayGetValueAtIndex(list, index), out, size, kCFStringEncodingUTF8);
}
*/
import "C"

func systemLanguages() []string {
	list := C.CFLocaleCopyPreferredLanguages()
	if list == 0 {
		return nil
	}
	defer C.CFRelease(C.CFTypeRef(list))
	var names []string
	for i := C.CFIndex(0); i < C.CFArrayGetCount(list); i++ {
		var tag [128]C.char
		if C.copyLanguage(list, i, &tag[0], C.CFIndex(len(tag))) != 0 {
			names = append(names, C.GoString(&tag[0]))
		}
	}
	return names
}
