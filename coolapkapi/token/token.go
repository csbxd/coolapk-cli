package token

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"strings"

	ios "github.com/XiaoMengXinX/FuckCoolapkToken-iOS"
)

// AppVersion and AppCode identify the iOS client this library speaks as.
const (
	AppVersion = "16.7.7"
	AppCode    = "2612221"
)

// APIVersion is the X-Api-Version header value.
const APIVersion = "16"

// Device describes an iPhone the client presents itself as.
type Device struct {
	ID            string `json:"id,omitempty"`
	Model         string `json:"model,omitempty"`
	HardwareID    string `json:"hardware_id,omitempty"`
	SystemVersion string `json:"system_version,omitempty"`
	SalesModel    string `json:"sales_model,omitempty"`
}

var mockDevices = []Device{
	{Model: "iPhone 15", HardwareID: "iPhone15,4", SalesModel: "MTLD3CH/A"},
	{Model: "iPhone 15", HardwareID: "iPhone15,4", SalesModel: "MTLG3CH/A"},
	{Model: "iPhone 16", HardwareID: "iPhone17,3", SalesModel: "MYEV3CH/A"},
	{Model: "iPhone 16", HardwareID: "iPhone17,3", SalesModel: "MYEW3CH/A"},
	{Model: "iPhone 17", HardwareID: "iPhone18,3", SalesModel: "MG6W4CH/A"},
	{Model: "iPhone 17", HardwareID: "iPhone18,3", SalesModel: "MG704CH/A"},
}

var mockSystemVersions = []string{"26.7", "26.7.1", "27.0.1"}

// NewMockDevice returns a randomly chosen mock iPhone identity with a fresh
// random ID and system version.
func NewMockDevice() Device {
	d := mockDevices[randInt(len(mockDevices))]
	d.SystemVersion = mockSystemVersions[randInt(len(mockSystemVersions))]
	d.ID = newDeviceID()
	return d
}

func randInt(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0
	}
	return int(v.Int64())
}

func newDeviceID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%X-%X-%X-%X-%X", randInt(1<<30), randInt(1<<30), randInt(1<<30), randInt(1<<30), randInt(1<<30))
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%X-%X-%X-%X-%X", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// GetDevice returns the X-Sdk-Int value for a device: the hardware ID with
// the system version when one is set, otherwise an obfuscated join of the
// device fields, reversed.
func GetDevice(id, model, hardwareID, systemVersion, salesModel string) string {
	version := strings.TrimSpace(systemVersion)
	if version != "" {
		return hardwareID + "/" + version
	}
	parts := []string{"", "", "", systemVersion, "Apple", "Apple", systemVersion, version}
	joined := strings.Join(parts, "; ")
	runes := []byte(joined)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return strings.TrimLeft(string(runes), ";")
}

// UserAgent returns the iOS client User-Agent for the device.
func (d Device) UserAgent() string {
	return fmt.Sprintf(
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148 (#Build; Apple; %s; %s; iOS_%s; %s) +iCoolMarket/%s-%s",
		d.HardwareID, d.SalesModel, strings.ReplaceAll(d.SystemVersion, ".", "_"), d.ID, AppVersion, AppCode)
}

// Headers returns the request headers the iOS client sends, generating
// the X-App-Token for the given Unix timestamp.
func (d Device) Headers(now int64) http.Header {
	h := http.Header{}
	h.Set("Accept", "*/*")
	h.Set("Accept-Encoding", "br;q=1.0, gzip;q=0.9, deflate;q=0.8")
	h.Set("Accept-Language", "zh-Hans-HK;q=1.0, zh-Hant-HK;q=0.9, en-HK;q=0.8")
	h.Set("X-Requested-With", "XMLHttpRequest")
	h.Set("X-Sdk-Locale", "zh-HK")
	h.Set("X-App-Id", "com.coolapk.app")
	h.Set("X-App-Version", AppVersion)
	h.Set("X-App-Code", AppCode)
	h.Set("X-Api-Version", APIVersion)
	h.Set("User-Agent", d.UserAgent())
	h.Set("X-Sdk-Int", d.SalesModel)
	h.Set("X-App-Device", GetDevice(d.ID, d.Model, d.HardwareID, d.SystemVersion, d.SalesModel))
	h.Set("X-App-Token", ios.GetToken(d.ID, now))
	return h
}

// GetToken generates an X-App-Token for a device ID at a Unix timestamp.
func GetToken(deviceID string, timestamp int64) string {
	return ios.GetToken(deviceID, timestamp)
}
