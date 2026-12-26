package caller

/*
#cgo LDFLAGS: -framework CoreFoundation -framework Security
#include <CoreFoundation/CoreFoundation.h>
#include <Security/Security.h>
#include <stdlib.h>

static bool signature_matches(int pid, const char *text) {
	bool matches = false;
	SecCodeRef code = NULL;
	SecRequirementRef requirement = NULL;
	CFNumberRef number = CFNumberCreate(NULL, kCFNumberIntType, &pid);
	CFStringRef string = CFStringCreateWithCString(NULL, text, kCFStringEncodingUTF8);
	const void *keys[] = {kSecGuestAttributePid};
	const void *values[] = {number};
	CFDictionaryRef attributes = CFDictionaryCreate(NULL, keys, values, 1,
		&kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);

	if (string != NULL &&
		SecRequirementCreateWithString(string, kSecCSDefaultFlags, &requirement) == errSecSuccess &&
		SecCodeCopyGuestWithAttributes(NULL, attributes, kSecCSDefaultFlags, &code) == errSecSuccess) {
		matches = SecCodeCheckValidity(code, kSecCSDefaultFlags, requirement) == errSecSuccess;
	}

	if (code != NULL) CFRelease(code);
	if (requirement != NULL) CFRelease(requirement);
	if (string != NULL) CFRelease(string);
	CFRelease(attributes);
	CFRelease(number);
	return matches;
}
*/
import "C"

import "unsafe"

func signatureMatches(pid int, requirement string) bool {
	text := C.CString(requirement)
	defer C.free(unsafe.Pointer(text))
	return bool(C.signature_matches(C.int(pid), text))
}
