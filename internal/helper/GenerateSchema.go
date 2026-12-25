package helper

import (
	"encoding/json"
	

	"github.com/invopop/jsonschema"
)

// T any means this T will become a type that can be reused throughout function
func GenerateSchema[T any]() map[string]any{
	reflector := jsonschema.Reflector{
		// Make it strict, don't allow adding another property outside struct
		AllowAdditionalProperties: false,
		// 
		DoNotReference: true,
	}

	var v T 

	// This transform the struct into json schema (remember! the output will be a schema not completed json object)
	s := reflector.Reflect(v)

	// Convert json schema into bytes
	b, err := json.Marshal(s)

	if err != nil {
		
		return nil
	}

	var out map[string]any

	// convert json bytes into map
	if err := json.Unmarshal(b, &out); err != nil {
		return nil
	}
	

	return out 

}