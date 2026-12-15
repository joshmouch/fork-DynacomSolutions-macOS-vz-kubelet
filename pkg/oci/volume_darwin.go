package oci

/*
#include <errno.h>
#include <stdint.h>
#include <string.h>
#include <sys/attr.h>
#include <unistd.h>

static int native_volume_uuid(int fd, unsigned char *uuid) {
    struct attrlist attributes = {
        .bitmapcount = ATTR_BIT_MAP_COUNT,
        .volattr = ATTR_VOL_INFO | ATTR_VOL_UUID
    };
    struct { uint32_t length; unsigned char uuid[16]; } volume = {0};
    if (fgetattrlist(fd, &attributes, &volume, sizeof(volume), 0) != 0) return -1;
    if (volume.length != sizeof(volume)) { errno = EINVAL; return -1; }
    memcpy(uuid, volume.uuid, sizeof(volume.uuid));
    return 0;
}
*/
import "C"

import (
	"encoding/hex"
	"errors"
	"fmt"
	"unsafe"
)

type nativeVolumeUUID string

func readNativeVolumeUUID(fd int) (nativeVolumeUUID, error) {
	var uuid [16]byte
	result, err := C.native_volume_uuid(C.int(fd), (*C.uchar)(unsafe.Pointer(&uuid[0])))
	if result != 0 {
		return "", fmt.Errorf("read native image volume UUID: %w", err)
	}
	var nonzero byte
	for _, value := range uuid {
		nonzero |= value
	}
	if nonzero == 0 {
		return "", errors.New("native image volume has no persistent UUID")
	}
	return nativeVolumeUUID(hex.EncodeToString(uuid[:])), nil
}
