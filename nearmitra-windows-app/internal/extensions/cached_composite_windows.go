//go:build windows

package extensions

// NewCachedCompositeAdapterFile reads one explicit bounded local file. The
// reader is only a saved-state port; loading the profile never invokes it.
func NewCachedCompositeAdapterFile(path string, reader CachedCapabilityReader) (AdapterDefinition, error) {
	data, err := readLocalProfileBytes(path)
	if err != nil {
		return AdapterDefinition{}, ErrCachedCompositeInvalid
	}
	profile, err := ParseCachedCompositeProfile(data)
	if err != nil {
		return AdapterDefinition{}, err
	}
	return NewCachedCompositeAdapter(profile, reader)
}
