package msgpack_miniz_dsc

import (
	"DSC_Middleware_Core/dsc/framework/model/compresses/miniz"
)

type compressionMethod struct{}

func (c *compressionMethod) Compress(data []byte) ([]byte, error) {
	return miniz.Compress(data)
}

func (c *compressionMethod) Decompress(data []byte) ([]byte, error) {
	return miniz.Decompress(data)
}
