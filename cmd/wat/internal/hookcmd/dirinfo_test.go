package hookcmd

import "os"

type dirInfo struct{ os.FileInfo }

func (dirInfo) IsDir() bool { return true }
