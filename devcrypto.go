package main

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/des"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/bits"
	"slices"
	"strings"
	"unicode/utf8"
)

// CipherReq asks a symmetric cipher to encrypt or decrypt text.
type CipherReq struct {
	Algo    string `json:"algo"`    // "pass", "aes", "3des", "des", "sm4"
	Mode    string `json:"mode"`    // "gcm", "cbc", "ctr", "ecb"
	Padding string `json:"padding"` // "pkcs7", "zero", "none"
	Format  string `json:"format"`  // "base64", "hex", "HEX"
	Key     string `json:"key"`     // passphrase (for "pass") or raw key
	KeyFmt  string `json:"keyFmt"`  // "utf8", "hex", "base64"
	IV      string `json:"iv"`      // nonce or IV
	IVFmt   string `json:"ivFmt"`   // "utf8", "hex", "base64"
	Text    string `json:"text"`    // plaintext (encrypt) or ciphertext (decrypt)
}

// RSAKeyPair holds a PEM-encoded RSA public and private key pair.
type RSAKeyPair struct {
	PublicKey  string `json:"publicKey"`
	PrivateKey string `json:"privateKey"`
}

// RSAReq asks RSA to encrypt, decrypt, sign or verify.
type RSAReq struct {
	Op         string `json:"op"`         // "encrypt", "decrypt", "sign", "verify"
	Scheme     string `json:"scheme"`     // "oaep-sha256", "oaep-sha1", "pkcs1v15", "pkcs1v15-sha256", "pss-sha256"
	Format     string `json:"format"`     // "base64", "hex", "HEX"
	PublicKey  string `json:"publicKey"`  // PEM or bare Base64
	PrivateKey string `json:"privateKey"` // PEM or bare Base64
	Text       string `json:"text"`       // plaintext (encrypt/sign/verify) or ciphertext (decrypt)
	Signature  string `json:"signature"`  // signature to check when Op == "verify"
}

const (
	passSaltLen  = 16
	passNonceLen = 12
	passIter     = 100_000
	passKeyLen   = 32
)

// Encrypt encrypts UTF-8 text with the chosen symmetric cipher and encodes
// the ciphertext as Base64 or Hex.
func (d *Dev) Encrypt(req CipherReq) (string, error) {
	if req.Text == "" {
		return "", errors.New("没有输入")
	}
	plain := []byte(req.Text)
	if req.Algo == "pass" {
		if req.Key == "" {
			return "", errors.New("请输入口令")
		}
		salt := make([]byte, passSaltLen)
		nonce := make([]byte, passNonceLen)
		if _, err := rand.Read(salt); err != nil {
			return "", err
		}
		if _, err := rand.Read(nonce); err != nil {
			return "", err
		}
		key, err := pbkdf2.Key(sha256.New, req.Key, salt, passIter, passKeyLen)
		if err != nil {
			return "", err
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return "", err
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			return "", err
		}
		out := make([]byte, 0, passSaltLen+passNonceLen+len(plain)+gcm.Overhead())
		out = append(out, salt...)
		out = append(out, nonce...)
		out = gcm.Seal(out, nonce, plain, nil)
		return encodeBytes(out, req.Format), nil
	}

	block, err := openBlock(req)
	if err != nil {
		return "", err
	}
	bs := block.BlockSize()
	mode := strings.ToLower(req.Mode)
	switch mode {
	case "gcm":
		if bs != 16 {
			return "", errors.New("GCM 模式只支持 128 位分组算法（AES / SM4）")
		}
		nonce, err := decodeBytes(req.IV, req.IVFmt, "Nonce")
		if err != nil {
			return "", err
		}
		if len(nonce) == 0 {
			return "", errors.New("GCM 模式需要填写 Nonce（推荐 12 字节）")
		}
		gcm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
		if err != nil {
			return "", err
		}
		return encodeBytes(gcm.Seal(nil, nonce, plain, nil), req.Format), nil
	case "cbc":
		iv, err := decodeIV(req, bs, "CBC")
		if err != nil {
			return "", err
		}
		padded, err := padBlocks(plain, bs, req.Padding)
		if err != nil {
			return "", err
		}
		out := make([]byte, len(padded))
		cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, padded)
		return encodeBytes(out, req.Format), nil
	case "ctr":
		iv, err := decodeIV(req, bs, "CTR")
		if err != nil {
			return "", err
		}
		out := make([]byte, len(plain))
		cipher.NewCTR(block, iv).XORKeyStream(out, plain)
		return encodeBytes(out, req.Format), nil
	case "ecb":
		padded, err := padBlocks(plain, bs, req.Padding)
		if err != nil {
			return "", err
		}
		out := make([]byte, len(padded))
		for i := 0; i < len(padded); i += bs {
			block.Encrypt(out[i:i+bs], padded[i:i+bs])
		}
		return encodeBytes(out, req.Format), nil
	default:
		return "", errors.New("不支持的加密模式")
	}
}

// Decrypt decodes Base64 or Hex ciphertext and decrypts it back to UTF-8 text.
func (d *Dev) Decrypt(req CipherReq) (string, error) {
	if strings.TrimSpace(req.Text) == "" {
		return "", errors.New("没有输入")
	}
	if req.Algo == "pass" {
		if req.Key == "" {
			return "", errors.New("请输入口令")
		}
		raw, err := decodeCiphertext(req.Text, req.Format)
		if err != nil {
			return "", err
		}
		// 16-byte salt + 12-byte nonce + 16-byte GCM tag at least.
		if len(raw) < passSaltLen+passNonceLen+16 {
			return "", errors.New("密文长度不对，请确认是口令加密生成的内容且格式（Base64 / Hex）一致")
		}
		salt := raw[:passSaltLen]
		nonce := raw[passSaltLen : passSaltLen+passNonceLen]
		ct := raw[passSaltLen+passNonceLen:]
		key, err := pbkdf2.Key(sha256.New, req.Key, salt, passIter, passKeyLen)
		if err != nil {
			return "", err
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return "", err
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			return "", err
		}
		plain, err := gcm.Open(nil, nonce, ct, nil)
		if err != nil {
			return "", errors.New("解密失败：口令不对或密文已损坏")
		}
		return toUTF8(plain)
	}

	block, err := openBlock(req)
	if err != nil {
		return "", err
	}
	ct, err := decodeCiphertext(req.Text, req.Format)
	if err != nil {
		return "", err
	}
	bs := block.BlockSize()
	mode := strings.ToLower(req.Mode)
	switch mode {
	case "gcm":
		if bs != 16 {
			return "", errors.New("GCM 模式只支持 128 位分组算法（AES / SM4）")
		}
		nonce, err := decodeBytes(req.IV, req.IVFmt, "Nonce")
		if err != nil {
			return "", err
		}
		if len(nonce) == 0 {
			return "", errors.New("GCM 模式需要填写 Nonce（推荐 12 字节）")
		}
		gcm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
		if err != nil {
			return "", err
		}
		plain, err := gcm.Open(nil, nonce, ct, nil)
		if err != nil {
			return "", errors.New("解密失败：密钥或 Nonce 不对，或密文已被篡改")
		}
		return toUTF8(plain)
	case "cbc":
		iv, err := decodeIV(req, bs, "CBC")
		if err != nil {
			return "", err
		}
		if len(ct) == 0 || len(ct)%bs != 0 {
			return "", fmt.Errorf("密文长度（%d 字节）不是块大小（%d 字节）的整数倍", len(ct), bs)
		}
		out := make([]byte, len(ct))
		cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, ct)
		plain, err := unpadBlocks(out, bs, req.Padding)
		if err != nil {
			return "", err
		}
		return toUTF8(plain)
	case "ctr":
		iv, err := decodeIV(req, bs, "CTR")
		if err != nil {
			return "", err
		}
		out := make([]byte, len(ct))
		cipher.NewCTR(block, iv).XORKeyStream(out, ct)
		return toUTF8(out)
	case "ecb":
		if len(ct) == 0 || len(ct)%bs != 0 {
			return "", fmt.Errorf("密文长度（%d 字节）不是块大小（%d 字节）的整数倍", len(ct), bs)
		}
		out := make([]byte, len(ct))
		for i := 0; i < len(ct); i += bs {
			block.Decrypt(out[i:i+bs], ct[i:i+bs])
		}
		plain, err := unpadBlocks(out, bs, req.Padding)
		if err != nil {
			return "", err
		}
		return toUTF8(plain)
	default:
		return "", errors.New("不支持的加密模式")
	}
}

func openBlock(req CipherReq) (cipher.Block, error) {
	key, err := decodeBytes(req.Key, req.KeyFmt, "密钥")
	if err != nil {
		return nil, err
	}
	switch strings.ToLower(req.Algo) {
	case "aes":
		if len(key) != 16 && len(key) != 24 && len(key) != 32 {
			return nil, fmt.Errorf("AES 密钥需要 16、24 或 32 字节（当前 %d 字节）", len(key))
		}
		return aes.NewCipher(key)
	case "sm4":
		if len(key) != 16 {
			return nil, fmt.Errorf("SM4 密钥需要 16 字节（当前 %d 字节）", len(key))
		}
		return newSM4Cipher(key)
	case "des":
		if len(key) != 8 {
			return nil, fmt.Errorf("DES 密钥需要 8 字节（当前 %d 字节）", len(key))
		}
		return des.NewCipher(key)
	case "3des":
		// Two-key Triple DES (16 bytes: K1 || K2) uses K3 = K1.
		if len(key) == 16 {
			key = append(slices.Clone(key), key[:8]...)
		}
		if len(key) != 24 {
			return nil, fmt.Errorf("3DES 密钥需要 24 字节或 16 字节双倍长（当前 %d 字节）", len(key))
		}
		return des.NewTripleDESCipher(key)
	default:
		return nil, errors.New("不支持的算法")
	}
}

func decodeIV(req CipherReq, bs int, mode string) ([]byte, error) {
	iv, err := decodeBytes(req.IV, req.IVFmt, "IV")
	if err != nil {
		return nil, err
	}
	if len(iv) != bs {
		return nil, fmt.Errorf("%s 模式的 IV 需要 %d 字节（当前 %d 字节）", mode, bs, len(iv))
	}
	return iv, nil
}

func padBlocks(b []byte, bs int, kind string) ([]byte, error) {
	switch strings.ToLower(kind) {
	case "", "pkcs7", "pkcs5":
		n := bs - (len(b) % bs)
		out := make([]byte, len(b)+n)
		copy(out, b)
		for i := len(b); i < len(out); i++ {
			out[i] = byte(n)
		}
		return out, nil
	case "zero":
		rem := len(b) % bs
		if len(b) > 0 && rem == 0 {
			return slices.Clone(b), nil
		}
		n := bs - rem
		out := make([]byte, len(b)+n)
		copy(out, b)
		return out, nil
	case "none":
		if len(b)%bs != 0 {
			return nil, fmt.Errorf("无填充模式下输入长度（%d 字节）必须是 %d 字节的整数倍", len(b), bs)
		}
		return slices.Clone(b), nil
	default:
		return nil, errors.New("不支持的填充方式")
	}
}

func unpadBlocks(b []byte, bs int, kind string) ([]byte, error) {
	if len(b) == 0 || len(b)%bs != 0 {
		return nil, errors.New("解密数据长度不对")
	}
	switch strings.ToLower(kind) {
	case "", "pkcs7", "pkcs5":
		n := int(b[len(b)-1])
		if n < 1 || n > bs || n > len(b) {
			return nil, errors.New("解密失败：填充不正确，请检查密钥、IV、模式或填充方式")
		}
		for _, v := range b[len(b)-n:] {
			if int(v) != n {
				return nil, errors.New("解密失败：填充不正确，请检查密钥、IV、模式或填充方式")
			}
		}
		return b[:len(b)-n], nil
	case "zero":
		return bytes.TrimRight(b, "\x00"), nil
	case "none":
		return b, nil
	default:
		return nil, errors.New("不支持的填充方式")
	}
}

func decodeBytes(s, format, label string) ([]byte, error) {
	switch strings.ToLower(format) {
	case "", "utf8":
		return []byte(s), nil
	case "hex":
		return decodeHexFlex(s, label)
	case "base64":
		return decodeBase64Flex(s, label)
	default:
		return nil, errors.New("不支持的编码格式")
	}
}

func decodeCiphertext(s, format string) ([]byte, error) {
	switch format {
	case "hex", "HEX":
		return decodeHexFlex(s, "密文")
	default:
		return decodeBase64Flex(s, "密文")
	}
}

func decodeHexFlex(s, label string) ([]byte, error) {
	clean := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '\r', '\n', ':':
			return -1
		}
		return r
	}, strings.TrimSpace(s))
	if strings.HasPrefix(clean, "0x") || strings.HasPrefix(clean, "0X") {
		clean = clean[2:]
	}
	if len(clean)%2 != 0 {
		return nil, fmt.Errorf("%s的 Hex 长度必须是偶数", label)
	}
	b, err := hex.DecodeString(clean)
	if err != nil {
		return nil, fmt.Errorf("%s不是有效的 Hex", label)
	}
	return b, nil
}

func decodeBase64Flex(s, label string) ([]byte, error) {
	clean := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '\r', '\n':
			return -1
		case '-':
			return '+'
		case '_':
			return '/'
		}
		return r
	}, strings.TrimSpace(s))
	clean = strings.TrimRight(clean, "=")
	b, err := base64.RawStdEncoding.DecodeString(clean)
	if err != nil {
		return nil, fmt.Errorf("%s不是有效的 Base64", label)
	}
	return b, nil
}

func encodeBytes(b []byte, format string) string {
	switch format {
	case "hex":
		return hex.EncodeToString(b)
	case "HEX":
		return strings.ToUpper(hex.EncodeToString(b))
	default:
		return base64.StdEncoding.EncodeToString(b)
	}
}

func toUTF8(b []byte) (string, error) {
	if !utf8.Valid(b) {
		return "", errors.New("解密结果不是有效的 UTF-8 文本，请检查密钥、IV 或模式")
	}
	return string(b), nil
}

// ---- RSA ----

// GenerateRSA makes a new PEM-encoded RSA key pair (PKCS#8 private key and
// PKIX public key).
func (d *Dev) GenerateRSA(bits int) (RSAKeyPair, error) {
	if bits != 1024 && bits != 2048 && bits != 3072 && bits != 4096 {
		bits = 2048
	}
	priv, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return RSAKeyPair{}, err
	}
	privDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return RSAKeyPair{}, err
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		return RSAKeyPair{}, err
	}
	return RSAKeyPair{
		PublicKey:  string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})),
		PrivateKey: string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privDER})),
	}, nil
}

// RSA encrypts, decrypts, signs or verifies with PEM or bare-Base64 RSA keys.
func (d *Dev) RSA(req RSAReq) (string, error) {
	switch req.Op {
	case "encrypt":
		if req.Text == "" {
			return "", errors.New("没有输入")
		}
		pub, err := parseRSAPublic(req.PublicKey, req.PrivateKey)
		if err != nil {
			return "", err
		}
		plain := []byte(req.Text)
		var out []byte
		switch req.Scheme {
		case "", "oaep-sha256":
			if maxLen := pub.Size() - 2*sha256.Size - 2; len(plain) > maxLen {
				return "", fmt.Errorf("内容太长（%d 字节，当前密钥 OAEP-SHA256 最多加密 %d 字节），长内容请用 AES", len(plain), maxLen)
			}
			out, err = rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, plain, nil)
		case "oaep-sha1":
			if maxLen := pub.Size() - 2*sha1.Size - 2; len(plain) > maxLen {
				return "", fmt.Errorf("内容太长（%d 字节，当前密钥 OAEP-SHA1 最多加密 %d 字节），长内容请用 AES", len(plain), maxLen)
			}
			out, err = rsa.EncryptOAEP(sha1.New(), rand.Reader, pub, plain, nil)
		case "pkcs1v15":
			if maxLen := pub.Size() - 11; len(plain) > maxLen {
				return "", fmt.Errorf("内容太长（%d 字节，当前密钥 PKCS#1 v1.5 最多加密 %d 字节），长内容请用 AES", len(plain), maxLen)
			}
			out, err = rsa.EncryptPKCS1v15(rand.Reader, pub, plain)
		default:
			return "", errors.New("不支持的填充方式")
		}
		if err != nil {
			return "", err
		}
		return encodeBytes(out, req.Format), nil

	case "decrypt":
		if strings.TrimSpace(req.Text) == "" {
			return "", errors.New("没有输入")
		}
		priv, err := parseRSAPrivate(req.PrivateKey)
		if err != nil {
			return "", err
		}
		ct, err := decodeCiphertext(req.Text, req.Format)
		if err != nil {
			return "", err
		}
		var plain []byte
		switch req.Scheme {
		case "", "oaep-sha256":
			plain, err = rsa.DecryptOAEP(sha256.New(), rand.Reader, priv, ct, nil)
		case "oaep-sha1":
			plain, err = rsa.DecryptOAEP(sha1.New(), rand.Reader, priv, ct, nil)
		case "pkcs1v15":
			plain, err = rsa.DecryptPKCS1v15(rand.Reader, priv, ct)
		default:
			return "", errors.New("不支持的填充方式")
		}
		if err != nil {
			return "", errors.New("RSA 解密失败：请检查私钥、填充方式或密文格式")
		}
		return toUTF8(plain)

	case "sign":
		if req.Text == "" {
			return "", errors.New("没有输入要签名的原文")
		}
		priv, err := parseRSAPrivate(req.PrivateKey)
		if err != nil {
			return "", err
		}
		sum := sha256.Sum256([]byte(req.Text))
		var sig []byte
		switch req.Scheme {
		case "pss-sha256":
			sig, err = rsa.SignPSS(rand.Reader, priv, crypto.SHA256, sum[:], &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash})
		case "", "pkcs1v15-sha256":
			sig, err = rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, sum[:])
		default:
			return "", errors.New("不支持的签名算法")
		}
		if err != nil {
			return "", err
		}
		return encodeBytes(sig, req.Format), nil

	case "verify":
		if req.Text == "" {
			return "", errors.New("请在左侧输入要验签的原文")
		}
		if strings.TrimSpace(req.Signature) == "" {
			return "", errors.New("请在右侧结果框粘贴要验证的签名")
		}
		pub, err := parseRSAPublic(req.PublicKey, req.PrivateKey)
		if err != nil {
			return "", err
		}
		sig, err := decodeCiphertext(req.Signature, req.Format)
		if err != nil {
			return "", errors.New("签名格式不对：" + err.Error())
		}
		sum := sha256.Sum256([]byte(req.Text))
		switch req.Scheme {
		case "pss-sha256":
			err = rsa.VerifyPSS(pub, crypto.SHA256, sum[:], sig, &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthAuto})
		case "", "pkcs1v15-sha256":
			err = rsa.VerifyPKCS1v15(pub, crypto.SHA256, sum[:], sig)
		default:
			return "", errors.New("不支持的签名算法")
		}
		if err != nil {
			return "", errors.New("验签未通过：签名与原文或公钥不匹配")
		}
		return "ok", nil

	default:
		return "", errors.New("不支持的 RSA 操作")
	}
}

func parseKeyDER(raw, label string) ([]byte, string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, "", fmt.Errorf("请先填写%s", label)
	}
	if b, _ := pem.Decode([]byte(raw)); b != nil {
		if strings.Contains(b.Type, "ENCRYPTED") || strings.Contains(b.Headers["Proc-Type"], "ENCRYPTED") {
			return nil, "", errors.New("不支持带口令保护的加密私钥，请先转为无口令 PEM")
		}
		return b.Bytes, b.Type, nil
	}
	der, err := decodeBase64Flex(raw, label)
	if err != nil {
		return nil, "", fmt.Errorf("解析%s失败：请粘贴 PEM 或 Base64 密钥", label)
	}
	return der, "", nil
}

func parseRSAPrivate(raw string) (*rsa.PrivateKey, error) {
	der, _, err := parseKeyDER(raw, "私钥")
	if err != nil {
		return nil, err
	}
	if k, err := x509.ParsePKCS8PrivateKey(der); err == nil {
		rk, ok := k.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("该私钥不是 RSA 私钥")
		}
		return rk, nil
	}
	if rk, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return rk, nil
	}
	return nil, errors.New("解析 RSA 私钥失败（支持 PKCS#8 和 PKCS#1）")
}

func parseRSAPublic(pubRaw, privRaw string) (*rsa.PublicKey, error) {
	if strings.TrimSpace(pubRaw) == "" && strings.TrimSpace(privRaw) != "" {
		priv, err := parseRSAPrivate(privRaw)
		if err != nil {
			return nil, err
		}
		return &priv.PublicKey, nil
	}
	der, _, err := parseKeyDER(pubRaw, "公钥")
	if err != nil {
		return nil, err
	}
	if k, err := x509.ParsePKIXPublicKey(der); err == nil {
		rk, ok := k.(*rsa.PublicKey)
		if !ok {
			return nil, errors.New("该公钥不是 RSA 公钥")
		}
		return rk, nil
	}
	if rk, err := x509.ParsePKCS1PublicKey(der); err == nil {
		return rk, nil
	}
	// In case a private key was pasted into the public key box.
	if priv, err := parseRSAPrivate(pubRaw); err == nil {
		return &priv.PublicKey, nil
	}
	return nil, errors.New("解析 RSA 公钥失败（支持 PKIX 和 PKCS#1）")
}

// ---- SM4 (GB/T 32907-2016) ----

type sm4Cipher struct {
	rk [32]uint32
}

var sm4FK = [4]uint32{0xa3b1bac6, 0x56aa3350, 0x677d9197, 0xb27022dc}

var sm4Sbox = [256]byte{
	0xd6, 0x90, 0xe9, 0xfe, 0xcc, 0xe1, 0x3d, 0xb7, 0x16, 0xb6, 0x14, 0xc2, 0x28, 0xfb, 0x2c, 0x05,
	0x2b, 0x67, 0x9a, 0x76, 0x2a, 0xbe, 0x04, 0xc3, 0xaa, 0x44, 0x13, 0x26, 0x49, 0x86, 0x06, 0x99,
	0x9c, 0x42, 0x50, 0xf4, 0x91, 0xef, 0x98, 0x7a, 0x33, 0x54, 0x0b, 0x43, 0xed, 0xcf, 0xac, 0x62,
	0xe4, 0xb3, 0x1c, 0xa9, 0xc9, 0x08, 0xe8, 0x95, 0x80, 0xdf, 0x94, 0xfa, 0x75, 0x8f, 0x3f, 0xa6,
	0x47, 0x07, 0xa7, 0xfc, 0xf3, 0x73, 0x17, 0xba, 0x83, 0x59, 0x3c, 0x19, 0xe6, 0x85, 0x4f, 0xa8,
	0x68, 0x6b, 0x81, 0xb2, 0x71, 0x64, 0xda, 0x8b, 0xf8, 0xeb, 0x0f, 0x4b, 0x70, 0x56, 0x9d, 0x35,
	0x1e, 0x24, 0x0e, 0x5e, 0x63, 0x58, 0xd1, 0xa2, 0x25, 0x22, 0x7c, 0x3b, 0x01, 0x21, 0x78, 0x87,
	0xd4, 0x00, 0x46, 0x57, 0x9f, 0xd3, 0x27, 0x52, 0x4c, 0x36, 0x02, 0xe7, 0xa0, 0xc4, 0xc8, 0x9e,
	0xea, 0xbf, 0x8a, 0xd2, 0x40, 0xc7, 0x38, 0xb5, 0xa3, 0xf7, 0xf2, 0xce, 0xf9, 0x61, 0x15, 0xa1,
	0xe0, 0xae, 0x5d, 0xa4, 0x9b, 0x34, 0x1a, 0x55, 0xad, 0x93, 0x32, 0x30, 0xf5, 0x8c, 0xb1, 0xe3,
	0x1d, 0xf6, 0xe2, 0x2e, 0x82, 0x66, 0xca, 0x60, 0xc0, 0x29, 0x23, 0xab, 0x0d, 0x53, 0x4e, 0x6f,
	0xd5, 0xdb, 0x37, 0x45, 0xde, 0xfd, 0x8e, 0x2f, 0x03, 0xff, 0x6a, 0x72, 0x6d, 0x6c, 0x5b, 0x51,
	0x8d, 0x1b, 0xaf, 0x92, 0xbb, 0xdd, 0xbc, 0x7f, 0x11, 0xd9, 0x5c, 0x41, 0x1f, 0x10, 0x5a, 0xd8,
	0x0a, 0xc1, 0x31, 0x88, 0xa5, 0xcd, 0x7b, 0xbd, 0x2d, 0x74, 0xd0, 0x12, 0xb8, 0xe5, 0xb4, 0xb0,
	0x89, 0x69, 0x97, 0x4a, 0x0c, 0x96, 0x77, 0x7e, 0x65, 0xb9, 0xf1, 0x09, 0xc5, 0x6e, 0xc6, 0x84,
	0x18, 0xf0, 0x7d, 0xec, 0x3a, 0xdc, 0x4d, 0x20, 0x79, 0xee, 0x5f, 0x3e, 0xd7, 0xcb, 0x39, 0x48,
}

func sm4Tau(a uint32) uint32 {
	return uint32(sm4Sbox[byte(a>>24)])<<24 |
		uint32(sm4Sbox[byte(a>>16)])<<16 |
		uint32(sm4Sbox[byte(a>>8)])<<8 |
		uint32(sm4Sbox[byte(a)])
}

func sm4CK(i int) uint32 {
	b0 := byte((4*i + 0) * 7)
	b1 := byte((4*i + 1) * 7)
	b2 := byte((4*i + 2) * 7)
	b3 := byte((4*i + 3) * 7)
	return uint32(b0)<<24 | uint32(b1)<<16 | uint32(b2)<<8 | uint32(b3)
}

func newSM4Cipher(key []byte) (cipher.Block, error) {
	if len(key) != 16 {
		return nil, errors.New("SM4 密钥需要 16 字节")
	}
	var k [36]uint32
	for i := range 4 {
		k[i] = binary.BigEndian.Uint32(key[i*4:]) ^ sm4FK[i]
	}
	c := &sm4Cipher{}
	for i := range 32 {
		b := sm4Tau(k[i+1] ^ k[i+2] ^ k[i+3] ^ sm4CK(i))
		rk := k[i] ^ b ^ bits.RotateLeft32(b, 13) ^ bits.RotateLeft32(b, 23)
		k[i+4] = rk
		c.rk[i] = rk
	}
	return c, nil
}

func (c *sm4Cipher) BlockSize() int { return 16 }

func (c *sm4Cipher) Encrypt(dst, src []byte) { c.crypt(dst, src, false) }

func (c *sm4Cipher) Decrypt(dst, src []byte) { c.crypt(dst, src, true) }

func (c *sm4Cipher) crypt(dst, src []byte, dec bool) {
	x0 := binary.BigEndian.Uint32(src[0:4])
	x1 := binary.BigEndian.Uint32(src[4:8])
	x2 := binary.BigEndian.Uint32(src[8:12])
	x3 := binary.BigEndian.Uint32(src[12:16])
	for i := range 32 {
		rk := c.rk[i]
		if dec {
			rk = c.rk[31-i]
		}
		b := sm4Tau(x1 ^ x2 ^ x3 ^ rk)
		t := b ^ bits.RotateLeft32(b, 2) ^ bits.RotateLeft32(b, 10) ^ bits.RotateLeft32(b, 18) ^ bits.RotateLeft32(b, 24)
		x0, x1, x2, x3 = x1, x2, x3, x0^t
	}
	binary.BigEndian.PutUint32(dst[0:4], x3)
	binary.BigEndian.PutUint32(dst[4:8], x2)
	binary.BigEndian.PutUint32(dst[8:12], x1)
	binary.BigEndian.PutUint32(dst[12:16], x0)
}
