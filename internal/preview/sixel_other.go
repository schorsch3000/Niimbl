//go:build !unix

package preview

import "os"

func supportsSixel(*os.File) bool { return false }
