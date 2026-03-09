package md5

import (
	"crypto/md5"
	"encoding/hex"
)

const secret = "zesty"

func MD5Encrypt(data string) string {
	h := md5.New()
	h.Write([]byte(secret + data))
	return hex.EncodeToString(h.Sum(nil))
}
