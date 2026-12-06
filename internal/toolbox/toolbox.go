package toolbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// HashResult holds all common digest/hash outputs for an input string.
type HashResult struct {
	MD5Lower32 string `json:"md5Lower32"`
	MD5Upper32 string `json:"md5Upper32"`
	MD5Lower16 string `json:"md5Lower16"`
	MD5Upper16 string `json:"md5Upper16"`
	SHA1       string `json:"sha1"`
	SHA256     string `json:"sha256"`
	SHA512     string `json:"sha512"`
	HMACSHA256 string `json:"hmacSha256"`
}

// ComputeHashes computes MD5 (32/16 upper/lower), SHA-1, SHA-256, SHA-512, and optional HMAC-SHA256.
func ComputeHashes(input, hmacKey string) HashResult {
	b := []byte(input)
	m := md5.Sum(b)
	mHex := hex.EncodeToString(m[:])
	mUpper := strings.ToUpper(mHex)

	s1 := sha1.Sum(b)
	s256 := sha256.Sum256(b)
	s512 := sha512.Sum512(b)

	hmacOut := ""
	if hmacKey != "" {
		mac := hmac.New(sha256.New, []byte(hmacKey))
		mac.Write(b)
		hmacOut = hex.EncodeToString(mac.Sum(nil))
	}

	return HashResult{
		MD5Lower32: mHex,
		MD5Upper32: mUpper,
		MD5Lower16: mHex[8:24],
		MD5Upper16: mUpper[8:24],
		SHA1:       hex.EncodeToString(s1[:]),
		SHA256:     hex.EncodeToString(s256[:]),
		SHA512:     hex.EncodeToString(s512[:]),
		HMACSHA256: hmacOut,
	}
}

// AESEncrypt encrypts plaintext using AES-256-GCM with a SHA-256 derived key and random 12-byte nonce.
func AESEncrypt(plaintext, passphrase string) (string, error) {
	if passphrase == "" {
		return "", fmt.Errorf("请输入加密密钥")
	}
	key := sha256.Sum256([]byte(passphrase))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// AESDecrypt decrypts a Base64-encoded AES-256-GCM ciphertext produced by AESEncrypt.
func AESDecrypt(ciphertextB64, passphrase string) (string, error) {
	if passphrase == "" {
		return "", fmt.Errorf("请输入解密密钥")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(ciphertextB64))
	if err != nil {
		return "", fmt.Errorf("密文不是有效的 Base64 格式")
	}
	key := sha256.Sum256([]byte(passphrase))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ns := gcm.NonceSize()
	if len(raw) < ns {
		return "", fmt.Errorf("密文长度无效")
	}
	plain, err := gcm.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return "", fmt.Errorf("解密失败：密钥错误或密文已损坏")
	}
	return string(plain), nil
}

// IPLocationResult represents a resolved IP geolocation record.
type IPLocationResult struct {
	IP           string `json:"ip"`
	ResolvedFrom string `json:"resolvedFrom"`
	Country      string `json:"country"`
	Province     string `json:"province"`
	City         string `json:"city"`
	ISP          string `json:"isp"`
	FullAddr     string `json:"fullAddr"`
	Source       string `json:"source"`
	IP138URL     string `json:"ip138Url"`
}

var httpClient = &http.Client{Timeout: 8 * time.Second}

func decodeGBK(b []byte) string {
	decoded, err := io.ReadAll(transform.NewReader(strings.NewReader(string(b)), simplifiedchinese.GBK.NewDecoder()))
	if err != nil {
		return string(b)
	}
	return string(decoded)
}

var myIPRegex = regexp.MustCompile(`当前\s*IP[：:]\s*([0-9a-fA-F.:]+)\s+来自于[：:]\s*(.+)`)

// QueryIPLocation looks up geolocation for an IP/domain (or current public IP when query is empty).
// Supports official IP138 API when ip138Token is provided, plus fast built-in domestic lookup (pconline + ipip.net).
func QueryIPLocation(query, ip138Token string) (*IPLocationResult, error) {
	q := strings.TrimSpace(query)
	token := strings.TrimSpace(ip138Token)
	resolvedFrom := ""

	// Strip http(s):// prefix if user pasted a URL
	if strings.HasPrefix(q, "http://") || strings.HasPrefix(q, "https://") {
		if u, err := url.Parse(q); err == nil && u.Hostname() != "" {
			q = u.Hostname()
		}
	}

	// Empty query -> detect current public IP
	if q == "" {
		if res, err := queryMyPublicIP(); err == nil && res != nil && res.IP != "" {
			if token != "" {
				if ip138Res, err2 := queryIP138API(res.IP, token, ""); err2 == nil {
					return ip138Res, nil
				}
			}
			return res, nil
		}
		// Fallback to pconline self-IP lookup
		return queryPconline("", "")
	}

	targetIP := q
	if net.ParseIP(q) == nil {
		ips, err := net.LookupIP(q)
		if err != nil || len(ips) == 0 {
			return nil, fmt.Errorf("无法解析域名 %q：%v", q, err)
		}
		resolvedFrom = q
		targetIP = ips[0].String()
		for _, ip := range ips {
			if v4 := ip.To4(); v4 != nil {
				targetIP = v4.String()
				break
			}
		}
	}

	if token != "" {
		if res, err := queryIP138API(targetIP, token, resolvedFrom); err == nil {
			return res, nil
		}
	}

	return queryPconline(targetIP, resolvedFrom)
}

func queryMyPublicIP() (*IPLocationResult, error) {
	req, err := http.NewRequest(http.MethodGet, "https://myip.ipip.net/", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "curl/8.0")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return nil, err
	}
	line := strings.TrimSpace(string(body))
	m := myIPRegex.FindStringSubmatch(line)
	if len(m) < 3 {
		return nil, fmt.Errorf("unexpected myip response: %s", line)
	}
	ip := strings.TrimSpace(m[1])
	addr := strings.TrimSpace(m[2])
	parts := strings.Fields(addr)

	res := &IPLocationResult{
		IP:       ip,
		FullAddr: addr,
		Source:   "本机公网 IP (IPIP)",
		IP138URL: fmt.Sprintf("https://www.ip138.com/iplookup.php?ip=%s&action=2", url.QueryEscape(ip)),
	}
	if len(parts) >= 1 {
		res.Country = parts[0]
	}
	if len(parts) >= 2 {
		res.Province = parts[1]
	}
	if len(parts) >= 3 {
		res.City = parts[2]
	}
	if len(parts) >= 4 {
		res.ISP = strings.Join(parts[3:], " ")
	}
	return res, nil
}

func queryIP138API(ip, token, resolvedFrom string) (*IPLocationResult, error) {
	endpoint := fmt.Sprintf("https://api.ip138.com/ipdata/?ip=%s&datatype=jsonp&token=%s",
		url.QueryEscape(ip), url.QueryEscape(token))
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16384))
	if err != nil {
		return nil, err
	}
	var payload struct {
		Ret  string   `json:"ret"`
		IP   string   `json:"ip"`
		Data []string `json:"data"`
		Msg  string   `json:"msg"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	if payload.Ret != "ok" || len(payload.Data) == 0 {
		return nil, fmt.Errorf("IP138 返回错误: %s", payload.Msg)
	}
	get := func(i int) string {
		if i < len(payload.Data) {
			return strings.TrimSpace(payload.Data[i])
		}
		return ""
	}
	country, prov, city, isp := get(0), get(1), get(2), get(3)
	fullParts := make([]string, 0, 4)
	for _, s := range []string{country, prov, city, isp} {
		if s != "" {
			fullParts = append(fullParts, s)
		}
	}
	return &IPLocationResult{
		IP:           payload.IP,
		ResolvedFrom: resolvedFrom,
		Country:      country,
		Province:     prov,
		City:         city,
		ISP:          isp,
		FullAddr:     strings.Join(fullParts, " "),
		Source:       "IP138 官方接口",
		IP138URL:     fmt.Sprintf("https://www.ip138.com/iplookup.php?ip=%s&action=2", url.QueryEscape(payload.IP)),
	}, nil
}

func queryPconline(ip, resolvedFrom string) (*IPLocationResult, error) {
	endpoint := "https://whois.pconline.com.cn/ipJson.jsp?json=true"
	if ip != "" {
		endpoint = fmt.Sprintf("https://whois.pconline.com.cn/ipJson.jsp?ip=%s&json=true", url.QueryEscape(ip))
	}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("网络查询失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16384))
	if err != nil {
		return nil, err
	}
	utf8Str := strings.TrimSpace(decodeGBK(raw))
	var payload struct {
		IP   string `json:"ip"`
		Pro  string `json:"pro"`
		City string `json:"city"`
		Addr string `json:"addr"`
		Err  string `json:"err"`
	}
	if err := json.Unmarshal([]byte(utf8Str), &payload); err != nil {
		return nil, fmt.Errorf("解析归属地响应失败: %w", err)
	}
	resIP := strings.TrimSpace(payload.IP)
	if resIP == "" {
		resIP = ip
	}
	addr := strings.TrimSpace(payload.Addr)
	prov := strings.TrimSpace(payload.Pro)
	city := strings.TrimSpace(payload.City)

	country := "中国"
	isp := ""
	if prov == "" && city == "" {
		country = addr
	} else {
		fields := strings.Fields(addr)
		if len(fields) >= 2 {
			isp = fields[len(fields)-1]
		}
	}

	return &IPLocationResult{
		IP:           resIP,
		ResolvedFrom: resolvedFrom,
		Country:      country,
		Province:     prov,
		City:         city,
		ISP:          isp,
		FullAddr:     addr,
		Source:       "国内高速库 (IP138 详情直达)",
		IP138URL:     fmt.Sprintf("https://www.ip138.com/iplookup.php?ip=%s&action=2", url.QueryEscape(resIP)),
	}, nil
}
