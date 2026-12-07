package validator

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/anypb"
	"k8s.io/apimachinery/pkg/util/validation/field"

	dolphinv1 "github.com/ccfish2/infra/pkg/k8s/apis/dolphin.io/v1"
)

const listenerTypeURL = "type.googleapis.com/envoy.config.listener.v3.Listener"

func validService() *dolphinv1.ServiceListener {
	return &dolphinv1.ServiceListener{Name: "frontend", Namespace: "default", Ports: []uint16{80, 443}}
}

func validBackend() *dolphinv1.Service {
	return &dolphinv1.Service{Name: "backend", Namespace: "default", Ports: []string{"8080"}}
}

func validResource() dolphinv1.XDSResource {
	return dolphinv1.XDSResource{Any: &anypb.Any{TypeUrl: listenerTypeURL}}
}

// validSpec returns a spec that passes every rule; each test case mutates it.
func validSpec() *dolphinv1.DolphinEnvoyConfigSpec {
	return &dolphinv1.DolphinEnvoyConfigSpec{
		Services:        []*dolphinv1.ServiceListener{validService()},
		BackendServices: []*dolphinv1.Service{validBackend()},
		Resources:       []dolphinv1.XDSResource{validResource()},
	}
}

type wantErr struct {
	field string
	typ   field.ErrorType
}

func gotErrs(errs field.ErrorList) []wantErr {
	out := make([]wantErr, 0, len(errs))
	for _, e := range errs {
		out = append(out, wantErr{field: e.Field, typ: e.Type})
	}
	return out
}

func TestValidateDECSpec(t *testing.T) {
	required := field.ErrorTypeRequired
	invalid := field.ErrorTypeInvalid

	tests := []struct {
		name   string
		mutate func(s *dolphinv1.DolphinEnvoyConfigSpec)
		want   []wantErr // nil means the spec must be accepted
	}{
		// ---- accepted ----
		{
			name:   "fully valid spec",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {},
		},
		{
			name:   "empty spec is accepted",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) { *s = dolphinv1.DolphinEnvoyConfigSpec{} },
		},
		{
			name: "backend namespace is optional",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.BackendServices[0].Namespace = ""
			},
		},
		{
			name: "boundary ports 1 and 65535",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.Services[0].Ports = []uint16{1, 65535}
				s.BackendServices[0].Ports = []string{"1", "65535"}
			},
		},

		// ---- services ----
		{
			name: "service: nil entry",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.Services = []*dolphinv1.ServiceListener{nil}
			},
			want: []wantErr{{"spec.services[0]", required}},
		},
		{
			name: "service: missing name",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.Services[0].Name = ""
			},
			want: []wantErr{{"spec.services[0].name", required}},
		},
		{
			name: "service: missing namespace",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.Services[0].Namespace = ""
			},
			want: []wantErr{{"spec.services[0].namespace", required}},
		},
		{
			name: "service: empty ports",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.Services[0].Ports = []uint16{}
			},
			want: []wantErr{{"spec.services[0].ports", required}},
		},
		{
			name: "service: nil ports",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.Services[0].Ports = nil
			},
			want: []wantErr{{"spec.services[0].ports", required}},
		},
		{
			name: "service: port 0 is reported at its index",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.Services[0].Ports = []uint16{80, 0}
			},
			want: []wantErr{{"spec.services[0].ports[1]", invalid}},
		},
		{
			name: "service: empty entry reports every missing field",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.Services = []*dolphinv1.ServiceListener{{}}
			},
			want: []wantErr{
				{"spec.services[0].name", required},
				{"spec.services[0].namespace", required},
				{"spec.services[0].ports", required},
			},
		},
		{
			name: "service: error index points at the bad entry",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.Services = append(s.Services, &dolphinv1.ServiceListener{Name: "second", Ports: []uint16{80}})
			},
			want: []wantErr{{"spec.services[1].namespace", required}},
		},

		// ---- backendServices ----
		{
			name: "backend: nil entry",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.BackendServices = []*dolphinv1.Service{nil}
			},
			want: []wantErr{{"spec.backendServices[0]", required}},
		},
		{
			name: "backend: empty name",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.BackendServices[0].Name = ""
			},
			want: []wantErr{{"spec.backendServices[0].name", required}},
		},
		{
			name: "backend: no ports (reported under the JSON key 'number')",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.BackendServices[0].Ports = nil
			},
			want: []wantErr{{"spec.backendServices[0].number", required}},
		},
		{
			name: "backend: port 0",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.BackendServices[0].Ports = []string{"0"}
			},
			want: []wantErr{{"spec.backendServices[0].number[0]", invalid}},
		},
		{
			name: "backend: port above 65535",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.BackendServices[0].Ports = []string{"8080", "70000"}
			},
			want: []wantErr{{"spec.backendServices[0].number[1]", invalid}},
		},
		{
			name: "backend: named port is rejected",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.BackendServices[0].Ports = []string{"http"}
			},
			want: []wantErr{{"spec.backendServices[0].number[0]", invalid}},
		},
		{
			name: "backend: empty-string port",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.BackendServices[0].Ports = []string{""}
			},
			want: []wantErr{{"spec.backendServices[0].number[0]", invalid}},
		},
		{
			name: "backend: negative port",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.BackendServices[0].Ports = []string{"-1"}
			},
			want: []wantErr{{"spec.backendServices[0].number[0]", invalid}},
		},

		// ---- resources ----
		{
			name: "resource: zero value (nil Any)",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.Resources = []dolphinv1.XDSResource{{}}
			},
			want: []wantErr{{"spec.resources[0]", invalid}},
		},
		{
			name: "resource: Any with empty type URL",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.Resources = []dolphinv1.XDSResource{{Any: &anypb.Any{}}}
			},
			want: []wantErr{{"spec.resources[0]", invalid}},
		},
		{
			name: "resource: error index points at the bad entry",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.Resources = append(s.Resources, dolphinv1.XDSResource{})
			},
			want: []wantErr{{"spec.resources[1]", invalid}},
		},

		// ---- cross-section ----
		{
			name: "errors from all three sections are collected",
			mutate: func(s *dolphinv1.DolphinEnvoyConfigSpec) {
				s.Services[0].Namespace = ""
				s.BackendServices[0].Name = ""
				s.Resources = []dolphinv1.XDSResource{{}}
			},
			want: []wantErr{
				{"spec.services[0].namespace", required},
				{"spec.backendServices[0].name", required},
				{"spec.resources[0]", invalid},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := validSpec()
			tt.mutate(spec)

			errs := ValidateDECSpec(spec)

			if tt.want == nil {
				require.Empty(t, errs, "expected spec to be accepted, got: %v", errs)
				return
			}
			require.ElementsMatch(t, tt.want, gotErrs(errs), "full errors: %v", errs)
		})
	}
}

// XDSResource.UnmarshalJSON swallows decode failures and leaves an empty Any.
// This guards the exact situation the resource rule exists for: JSON that
// decodes "successfully" into a DEC but carries an unusable xDS resource.
func TestValidateDECSpecUndecodableResourceFromJSON(t *testing.T) {
	raw := `{
	  "apiVersion": "dolphin.io/v1",
	  "kind": "DolphinEnvoyConfig",
	  "metadata": {"name": "bad-resource", "namespace": "default"},
	  "spec": {
	    "services": [{"name": "frontend", "namespace": "default", "ports": [80]}],
	    "resources": [{"@type": "type.googleapis.com/does.not.Exist", "name": "x"}]
	  }
	}`

	var dec dolphinv1.DolphinEnvoyConfig
	require.NoError(t, json.Unmarshal([]byte(raw), &dec))

	errs := ValidateDECSpec(&dec.Spec)
	require.Equal(t, []wantErr{{"spec.resources[0]", field.ErrorTypeInvalid}}, gotErrs(errs))
}

// The rules are static: calling them must not mutate the object.
func TestValidateDECSpecDoesNotMutate(t *testing.T) {
	spec := validSpec()
	spec.Services[0].Namespace = ""
	before := spec.DeepCopy()

	_ = ValidateDECSpec(spec)

	require.True(t, before.DeepEqual(spec), "ValidateDECSpec modified its input")
}
