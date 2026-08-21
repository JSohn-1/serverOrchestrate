//go:generate go run -mod=mod entgo.io/ent/cmd/ent generate ./ent/schema
//go:generate go run github.com/ogen-go/ogen/cmd/ogen --config .ogen.yml ../api/openapi.yaml

package supervisor