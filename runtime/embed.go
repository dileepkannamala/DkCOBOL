package cobrt

import "embed"

//go:embed rt/*.c rt/*.h
var Files embed.FS
