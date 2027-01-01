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
	"strconv"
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
		enc, err := cdidEncodeUUID(p.IDFV, 0)
		if err != nil {
			return cdidPayload{}, err
		}
		p.IDFV = enc
	}
	if p.Install != "" {
		enc, err := cdidEncodeField(p.Install, 0)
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

// cdidEncodeField shifts printable ASCII into a printable range keyed by
// the seed, then reverses each half and interleaves them. Recovered from
// the release binary's decompilation.
func cdidEncodeField(value string, seed int64) (string, error) {
	for _, r := range value {
		if r < 0x20 || r > 0x7e {
			return "", fmt.Errorf("coolapk: CDID field supports printable ASCII only")
		}
	}
	shift := (seed % 1000) % 50
	enc := make([]byte, len(value))
	for i := 0; i < len(value); i++ {
		enc[i] = byte(((int(value[i])+int(shift)-31)%95+95)%95 + 32)
	}
	half := len(enc) / 2
	ceilHalf := (len(enc) + 1) / 2
	a := make([]byte, half)
	for i := 0; i < half; i++ {
		a[i] = enc[half-1-i]
	}
	b := make([]byte, len(enc)-ceilHalf)
	for i := 0; i < len(b); i++ {
		b[i] = enc[len(enc)-1-i]
	}
	out := make([]byte, 0, len(enc))
	for i := 0; i < len(a) || i < len(b); i++ {
		if i < len(a) {
			out = append(out, a[i])
		}
		if i < len(b) {
			out = append(out, b[i])
		}
	}
	return string(out), nil
}

// cdidEncodeUUID encodes an identifier through a byte-sum and its MD5.
func cdidEncodeUUID(value string, seed int64) (string, error) {
	for _, r := range value {
		if r < 0x20 || r > 0x7e {
			return "", fmt.Errorf("coolapk: CDID identity supports printable ASCII only")
		}
	}
	sum := 0
	for i := 0; i < len(value); i++ {
		sum += int(value[i])
	}
	digest := cdidMD5(strconv.Itoa(int(seed%100/10) + sum))
	if len(digest) > 6 {
		n := int(seed)
		if n > 1 {
			n--
		}
		if n > 0 && n < len(digest) {
			digest = digest[:n]
		}
	}
	return cdidEncodeField(digest, seed)
}

func cdidMD5(s string) string {
	sum := md5.Sum([]byte(s))
	return fmt.Sprintf("%x", sum)
}

var _ = time.Now
