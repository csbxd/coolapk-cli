package coolapk

import (
	"context"
	"time"

	"github.com/csbxd/coolapk-cli/coolapkapi/token"
)

// DeviceInfo is a snapshot of the device identity the client presents.
type DeviceInfo struct {
	token.Device
	HasCDID   bool
	AppDevice string
	AppToken  string
}

// UserAgent returns the User-Agent of the client's device.
func (c *Coolapk) UserAgent() string {
	return c.identitySnapshot().device.UserAgent()
}

// DeviceInfo returns the client's device identity and the header values it
// generates for it.
func (c *Coolapk) DeviceInfo() DeviceInfo {
	snap := c.identitySnapshot()
	now := time.Now().Unix()
	return DeviceInfo{
		Device:    snap.device,
		HasCDID:   snap.session.CDID != "",
		AppDevice: token.GetDevice(snap.device.ID, snap.device.Model, snap.device.HardwareID, snap.device.SystemVersion, snap.device.SalesModel),
		AppToken:  token.GetToken(snap.device.ID, now),
	}
}

// SetDeviceProfile replaces the device's model fields, keeping any field
// left blank.
func (c *Coolapk) SetDeviceProfile(model, hardwareID, salesModel, systemVersion string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if model != "" {
		c.Device.Model = model
	}
	if hardwareID != "" {
		c.Device.HardwareID = hardwareID
	}
	if salesModel != "" {
		c.Device.SalesModel = salesModel
	}
	if systemVersion != "" {
		c.Device.SystemVersion = systemVersion
	}
}

// RegenerateDeviceProfile picks another mock device, keeping the ID.
func (c *Coolapk) RegenerateDeviceProfile() {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := c.Device.ID
	c.Device = token.NewMockDevice()
	c.Device.ID = id
}

// ResetDeviceID makes the installation a new device, fetching a fresh
// CDID for a signed-in account.
func (c *Coolapk) ResetDeviceID(ctx context.Context) error {
	c.mu.Lock()
	c.Device = token.NewMockDevice()
	c.session.CDID = ""
	c.session.IDFV = ""
	c.session.InstallID = ""
	c.mu.Unlock()
	if c.Session().IsLoggedIn() {
		if _, err := c.EnsureCDIDWithCtx(ctx); err != nil {
			return err
		}
	}
	return nil
}
