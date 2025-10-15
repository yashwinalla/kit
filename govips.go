package image

import "github.com/davidbyttow/govips/v2/vips"

// StartupVips sets up the libvips support and ensures the versions are correct. Pass in nil for
// default configuration. Call it in the main() function.
func StartupVips(cfg Config) {
	vips.Startup((*vips.Config)(&cfg))
}

// ShutdownVips shuts down libvips. Call it during the application shutdown.
func ShutdownVips() {
	vips.Shutdown()
}
