package cbor_zstd_dsc

import (
	"dscModel/model/substitutiones/cbor_substitution"
)

type dictSubstitution struct{}

func (d *dictSubstitution) Encode(data map[string]interface{},
	dict map[string]int) map[interface{}]interface{} {
	return cbor_substitution.Encode(data, dict)
}

func (d *dictSubstitution) Decode(data map[interface{}]interface{},
	dict map[string]int) map[string]interface{} {
	return cbor_substitution.Decode(data, dict)
}
