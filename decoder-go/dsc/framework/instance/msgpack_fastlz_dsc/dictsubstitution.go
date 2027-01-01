package msgpack_fastlz_dsc

import (
	"DSC_Middleware_Core/dsc/framework/model/substitutiones/cbor_substitution"
)

type dictSubstitution struct{}

// Encode Key: 将String替换为Int
func (d *dictSubstitution) Encode(data map[string]interface{},
	dict map[string]int) map[interface{}]interface{} {

	return cbor_substitution.Encode(data, dict)
}

// Decode Key: 将Int替换为String
func (d *dictSubstitution) Decode(data map[interface{}]interface{},
	dict map[string]int) map[string]interface{} {

	return cbor_substitution.Decode(data, dict)
}
