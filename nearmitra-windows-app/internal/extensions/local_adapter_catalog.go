package extensions

import (
	"errors"
	"nearmitra-windows-app/internal/resource"
)

// LocalAdapterCatalog contains immutable approval metadata assembled only from
// explicit local configuration. It carries no provider, endpoint or credential
// and is not populated from discovery or a remote manifest. A nil catalog keeps
// the two existing approved v1 adapters.
type LocalAdapterCatalog struct{ catalog *adapterCatalog }

// Validate distinguishes the compatible nil default from an uninitialized
// non-nil value before the desktop composes any local storage or providers.
func (c *LocalAdapterCatalog) Validate() error {
	_, err := catalogFromLocal(c)
	return err
}

// NewLocalHTTPProfileCatalog validates and freezes up to thirty enabled local
// profiles alongside the two existing adapters. Construction never reads a
// sensor or opens a connection. Matching metadata is still not a read grant.
func NewLocalHTTPProfileCatalog(profiles []HTTPProfile) (*LocalAdapterCatalog, error) {
	return NewLocalAdapterCatalog(profiles, nil)
}

// NewLocalAdapterCatalog freezes only explicit local profiles for installed
// factories. A declaration never registers remote code or grants a source read.
func NewLocalAdapterCatalog(profiles []HTTPProfile, composites []resource.CompositeProfile) (*LocalAdapterCatalog, error) {
	if len(profiles)+len(composites) > maxAdapterRegistrations-len(defaultAdapterCatalog.entries) {
		return nil, ErrHTTPProfileInvalid
	}
	entries := append([]adapterRegistration(nil), defaultAdapterCatalog.entries...)
	for _, profile := range profiles {
		definition, err := NewHTTPProfileAdapter(profile)
		if err != nil {
			return nil, err
		}
		entries = append(entries, *definition.registration)
	}
	for _, profile := range composites {
		definition, err := NewCachedCompositeAdapter(profile, nil)
		if err != nil {
			return nil, err
		}
		entries = append(entries, *definition.registration)
	}
	catalog, err := newAdapterCatalog(entries)
	if err != nil {
		return nil, ErrHTTPProfileInvalid
	}
	return &LocalAdapterCatalog{catalog: catalog}, nil
}

// Manifests returns detached approved display metadata, never local profile
// endpoints or mappings. An invalid non-nil zero value exposes no operations.
func (c *LocalAdapterCatalog) Manifests() []Manifest {
	catalog, err := catalogFromLocal(c)
	if err != nil {
		return nil
	}
	return catalog.manifests()
}

func catalogFromLocal(c *LocalAdapterCatalog) (*adapterCatalog, error) {
	if c == nil {
		return defaultAdapterCatalog, nil
	}
	if c.catalog == nil || len(c.catalog.entries) == 0 {
		return nil, errors.New("local adapter approval catalog is unavailable")
	}
	return c.catalog, nil
}
