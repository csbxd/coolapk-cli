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

// FetchCDID asks the CDID service for an installation ID.
func FetchCDID(ctx context.Context, s Session) (string, error) {
	device := token.NewMockDevice()
	other := token.NewMockDevice()
	seed := time.Now().Unix() - 1660000000
	payload, err := buildCDIDPayload(device, other.ID, seed)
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

// cdidPayload is the JSON body the CDID service is sent. Field names are
// the obfuscated keys recovered from the release binary's type
// descriptors; the first ten are constants.
type cdidPayload struct {
	KU4 string     `json:"kU4"`
	Ke6 string     `json:"Ke6"`
	Gl1 string     `json:"Gl1"`
	Ih2 string     `json:"Ih2"`
	AAA string     `json:"AAA"`
	BBB string     `json:"BBB"`
	OW5 string     `json:"OW5"`
	Bj9 string     `json:"Bj9"`
	NP1 string     `json:"NP1"`
	Ls7 string     `json:"Ls7"`
	TP9 string     `json:"TP9"`
	Th1 int64      `json:"th1"`
	Tf8 cdidNested `json:"tf8"`
	Pm4 string     `json:"Pm4"`
	MT5 int64      `json:"mT5"`
	Zy4 string     `json:"Zy4"`
	Vv1 int        `json:"Vv1"`
	FU2 string     `json:"FU2"`
	TE9 string     `json:"TE9"`
	Dg2 string     `json:"Dg2"`
}

type cdidNested struct {
	FW2  string `json:"FW2"`
	SF2W string `json:"SF2W"`
	JS2  string `json:"JS2"`
	SJ2S string `json:"SJ2S"`
	SE1  string `json:"SE1"`
}

// buildCDIDPayload assembles the encoded identity payload from two mock
// devices and a time-derived seed.
func buildCDIDPayload(d token.Device, otherID string, seed int64) (cdidPayload, error) {
	encUUID, encUUIDRaw, err := cdidEncodeUUID(otherID, seed)
	if err != nil {
		return cdidPayload{}, err
	}
	encField, err := cdidEncodeField(d.HardwareID, seed)
	if err != nil {
		return cdidPayload{}, err
	}
	return cdidPayload{
		KU4: "qfywy_shuzilm_cn", Ke6: "com.coolapk.app", Gl1: "iOS", Ih2: "4.0.0",
		AAA: "v1.0", BBB: "v1.0", OW5: "16.7.7", Bj9: "2612221", NP1: "CoolMarket", Ls7: "酷安",
		TP9: d.SalesModel, Th1: seed,
		Tf8: cdidNested{FW2: d.Model, SF2W: d.HardwareID, JS2: encUUID, SJ2S: encUUIDRaw, SE1: d.SystemVersion},
		Pm4: d.ID, MT5: 0, Zy4: d.ID, Vv1: 0, FU2: encField, TE9: "", Dg2: "",
	}, nil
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

// cdidEncodeUUID encodes an identifier through a byte-sum and its MD5,
// returning the encoded form and the MD5 substring it was built from.
func cdidEncodeUUID(value string, seed int64) (string, string, error) {
	for _, r := range value {
		if r < 0x20 || r > 0x7e {
			return "", "", fmt.Errorf("coolapk: CDID identity supports printable ASCII only")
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
	enc, err := cdidEncodeField(digest, seed)
	return enc, digest, err
}

func cdidMD5(s string) string {
	sum := md5.Sum([]byte(s))
	return fmt.Sprintf("%x", sum)
}

var _ = time.Now
