package npm

// SetMaxPackageInfoBytes lowers the package metadata bound for a test, so
// one past it need not be tens of MiB, and returns what restores it.
func SetMaxPackageInfoBytes(n int64) (restore func()) {
	old := maxPackageInfoBytes
	maxPackageInfoBytes = n
	return func() { maxPackageInfoBytes = old }
}

// MaxTarballPackageJSONBytes is the bound on a tarball's package.json.
const MaxTarballPackageJSONBytes = maxTarballPackageJSONBytes
