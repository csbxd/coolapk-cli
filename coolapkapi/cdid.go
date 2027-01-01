package coolapk

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/csbxd/coolapk-cli/coolapkapi/token"
)

// cdidKey is the AES-128 key the CDID service encrypts with.
var cdidKey = []byte{'6', 'E', '4', '8', 'A', '7', 'D', '2', 0, 0, 0, 0, 0, 0, 0, 0}

// FetchCDID asks the CDID service for an installation ID for the session.
func FetchCDID(ctx context.Context, s Session) (string, error) {
	device := token.NewMockDevice()
	payload, err := buildCDIDPayload(s, device)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	deflated, err := cdidDeflate(raw)
	if err != nil {
		return "", err
	}
	encrypted, err := cdidEncrypt(deflated)
	if err != nil {
		return "", err
	}
	var lastErr error
	for _, host := range []string{"iuni.telecome.cn", "global-iuni.checktrustworthiness.com"} {
		cdid, err := fetchCDIDFrom(ctx, host, encrypted)
		if err == nil {
			return cdid, nil
		}
		lastErr = err
	}
	return "", fmt.Errorf("coolapk: CDID service unavailable: %w", lastErr)
}

// cdidPayload is the JSON body the CDID service is sent.
type cdidPayload struct {
	Device  string `json:"device"`
	IDFV    string `json:"idfv"`
	Install string `json:"install"`
	Token   string `json:"token"`
}

// buildCDIDPayload assembles the encoded identity fields.
func buildCDIDPayload(s Session, d token.Device) (cdidPayload, error) {
	p := cdidPayload{
		Device:  d.ID,
		IDFV:    s.IDFV,
		Install: s.InstallID,
		Token:   s.Token,
	}
	if p.IDFV != "" {
		enc, err := cdidEncodeUUID(p.IDFV)
		if err != nil {
			return cdidPayload{}, err
		}
		p.IDFV = enc
	}
	if p.Install != "" {
		enc, err := cdidEncodeField(p.Install, "install")
		if err != nil {
			return cdidPayload{}, err
		}
		p.Install = enc
	}
	return p, nil
}

func fetchCDIDFrom(ctx context.Context, host string, encrypted []byte) (string, error) {
	u := "https://" + host + "/i/mdna/report?v=1.0&p=" + cdidMD5("com.coolapk.app.dafqw4k1.4.0.0") +
		"&r=0&n=0&l=200&h=" + cdidMD5("0.psgS79lU")
	req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewReader(encrypted))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("sdkVer", "4.0.0")
	req.Header.Set("appname", "com.coolapk.app")
	req.Header.Set("User-Agent", "CoolMarket/2612221")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("coolapk: CDID HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var out struct {
		CDID string `json:"cdid"`
		Data string `json:"data"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("coolapk: CDID response is not JSON: %w", err)
	}
	if out.CDID != "" {
		return out.CDID, nil
	}
	if out.Data != "" {
		raw, err := hex.DecodeString(out.Data)
		if err != nil {
			return "", err
		}
		plain, err := cdidDecrypt(raw)
		if err != nil {
			return "", err
		}
		return string(plain), nil
	}
	return "", fmt.Errorf("coolapk: CDID service did not issue a device ID: %s", strings.TrimSpace(string(body)))
}

func cdidEncrypt(plain []byte) ([]byte, error) {
	block, err := aes.NewCipher(cdidKey)
	if err != nil {
		return nil, err
	}
	pad := aes.BlockSize - len(plain)%aes.BlockSize
	padded := make([]byte, len(plain)+pad)
	copy(padded, plain)
	for i := len(plain); i < len(padded); i++ {
		padded[i] = byte(pad)
	}
	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, make([]byte, aes.BlockSize)).CryptBlocks(out, padded)
	return out, nil
}

func cdidDecrypt(data []byte) ([]byte, error) {
	if len(data) == 0 || len(data)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("coolapk: invalid CDID ciphertext length")
	}
	block, err := aes.NewCipher(cdidKey)
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(data))
	cipher.NewCBCDecrypter(block, make([]byte, aes.BlockSize)).CryptBlocks(out, data)
	pad := int(out[len(out)-1])
	if pad == 0 || pad > aes.BlockSize || pad > len(out) {
		return nil, fmt.Errorf("coolapk: invalid CDID padding")
	}
	for _, b := range out[len(out)-pad:] {
		if int(b) != pad {
			return nil, fmt.Errorf("coolapk: invalid CDID padding")
		}
	}
	return out[:len(out)-pad], nil
}

func cdidDeflate(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w, err := zlib.NewWriterLevel(&buf, zlib.DefaultCompression)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// cdidEncodeField shifts printable ASCII into a printable range, keyed by
// the seed string's length.
func cdidEncodeField(value, seed string) (string, error) {
	for _, r := range value {
		if r < 0x20 || r > 0x7e {
			return "", fmt.Errorf("coolapk: CDID field supports printable ASCII only")
		}
	}
	shift := (len(seed) % 1000) % 50
	out := make([]byte, len(value))
	for i := 0; i < len(value); i++ {
		out[i] = byte(((int(value[i])+shift-31)%95+95)%95 + 1)
	}
	return string(out), nil
}

// cdidEncodeUUID encodes an identifier through its MD5.
func cdidEncodeUUID(value string) (string, error) {
	for _, r := range value {
		if r < 0x20 || r > 0x7e {
			return "", fmt.Errorf("coolapk: CDID identity supports printable ASCII only")
		}
	}
	return cdidEncodeField(cdidMD5(value), "uuid")
}

func cdidMD5(s string) string {
	sum := md5.Sum([]byte(s))
	return fmt.Sprintf("%x", sum)
}

var _ = time.Now
