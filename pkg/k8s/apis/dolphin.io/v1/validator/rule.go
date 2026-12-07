package validator

import (
	"strconv"

	"k8s.io/apimachinery/pkg/util/validation/field"

	dolphinv1 "github.com/ccfish2/infra/pkg/k8s/apis/dolphin.io/v1"
)

func ValidateDECSpec(spec *dolphinv1.DolphinEnvoyConfigSpec) field.ErrorList {
	var errs field.ErrorList
	errs = append(errs, validateServices(spec.Services, field.NewPath("spec", "services"))...)
	errs = append(errs, validateBackendServices(spec.BackendServices, field.NewPath("spec", "backendServices"))...)
	errs = append(errs, validateResources(spec.Resources, field.NewPath("spec", "resources"))...)
	return errs
}

func validateServices(svcs []*dolphinv1.ServiceListener, base *field.Path) field.ErrorList {
	var errs field.ErrorList
	for i, s := range svcs {
		p := base.Index(i)
		if s == nil {
			errs = append(errs, field.Required(p, "entry must not be null"))
			continue
		}
		if s.Name == "" {
			errs = append(errs, field.Required(p.Child("name"), "name is required"))
		}
		if s.Namespace == "" {
			errs = append(errs, field.Required(p.Child("namespace"), "namespace is required"))
		}
		if len(s.Ports) == 0 {
			errs = append(errs, field.Required(p.Child("ports"), "at least one port is required"))
		}
		for j, port := range s.Ports {
			if port == 0 {
				errs = append(errs, field.Invalid(p.Child("ports").Index(j), port, "must be between 1 and 65535"))
			}
		}
	}
	return errs
}

func validateBackendServices(svcs []*dolphinv1.Service, base *field.Path) field.ErrorList {
	var errs field.ErrorList
	for i, b := range svcs {
		p := base.Index(i)
		if b == nil {
			errs = append(errs, field.Required(p, "entry must not be null"))
			continue
		}
		if b.Name == "" {
			errs = append(errs, field.Required(p.Child("name"), "name is required"))
		}
		// Go field is Ports, JSON key is "number", so error paths use "number"
		if len(b.Ports) == 0 {
			errs = append(errs, field.Required(p.Child("number"), "at least one port is required"))
		}
		for j, s := range b.Ports {
			if n, err := strconv.ParseUint(s, 10, 16); err != nil || n == 0 {
				errs = append(errs, field.Invalid(p.Child("number").Index(j), s, "must be an integer between 1 and 65535"))
			}
		}
	}
	return errs
}

func validateResources(res []dolphinv1.XDSResource, base *field.Path) field.ErrorList {
	var errs field.ErrorList
	for i, r := range res {
		// XDSResource.UnmarshalJSON swallows decode errors and leaves Any empty
		if r.Any == nil || r.Any.TypeUrl == "" {
			errs = append(errs, field.Invalid(base.Index(i), "<undecodable>",
				"xDS resource could not be decoded (missing or unknown @type)"))
		}
	}
	return errs
}
