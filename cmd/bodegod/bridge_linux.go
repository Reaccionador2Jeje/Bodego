package main

import "github.com/moby/moby/v2/daemon/libnetwork/drivers/bridge"

func init() {
	// Let the driver manage the Bodego bridge without claiming Docker's docker0.
	bridge.DefaultBridgeName = "bodego0"
}
