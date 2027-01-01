package msgpack_fastlz_dsc

import (
	"DSC_Middleware_Core/dsc/framework/model/compresses/fastlz"
)

type compressionMethod struct{}

func (c *compressionMethod) Compress(data []byte) ([]byte, error) {
	return fastlz.Compress(data)
}

func (c *compressionMethod) Decompress(data []byte) ([]byte, error) {
	return fastlz.Decompress(data)
}
