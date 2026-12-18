package main

import (
	"encoding/hex"
	"strings"
	"testing"
)

func TestSM4StandardVectors(t *testing.T) {
	// GB/T 32907-2016 Appendix A.1 & A.2
	key, _ := hex.DecodeString("0123456789abcdeffedcba9876543210")
	in, _ := hex.DecodeString("0123456789abcdeffedcba9876543210")
	c, err := newSM4Cipher(key)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]byte, 16)
	c.Encrypt(out, in)
	if got := hex.EncodeToString(out); got != "681edf34d206965e86b3e94f536e4246" {
		t.Fatalf("SM4 A.1 got %s", got)
	}
	back := make([]byte, 16)
	c.Decrypt(back, out)
	if hex.EncodeToString(back) != "0123456789abcdeffedcba9876543210" {
		t.Fatalf("SM4 decrypt got %x", back)
	}
	buf := append([]byte(nil), in...)
	for range 1_000_000 {
		c.Encrypt(buf, buf)
	}
	if got := hex.EncodeToString(buf); got != "595298c7c6fd271f0402f804c33d3f66" {
		t.Fatalf("SM4 A.2 1,000,000 rounds got %s", got)
	}
}

func TestPassCipher(t *testing.T) {
	d := &Dev{}
	plain := "工具箱口令加密测试 🔑\n第二行"
	c1, err := d.Encrypt(CipherReq{Algo: "pass", Key: "secret-口令", Format: "base64", Text: plain})
	if err != nil {
		t.Fatal(err)
	}
	c2, err := d.Encrypt(CipherReq{Algo: "pass", Key: "secret-口令", Format: "base64", Text: plain})
	if err != nil {
		t.Fatal(err)
	}
	if c1 == c2 {
		t.Fatal("passphrase encryption reused salt/nonce")
	}
	got, err := d.Decrypt(CipherReq{Algo: "pass", Key: "secret-口令", Format: "base64", Text: c1})
	if err != nil || got != plain {
		t.Fatalf("decrypt got %q err=%v", got, err)
	}
	if _, err := d.Decrypt(CipherReq{Algo: "pass", Key: "wrong", Format: "base64", Text: c1}); err == nil {
		t.Fatal("wrong passphrase succeeded")
	}
	// Hex output format
	chex, err := d.Encrypt(CipherReq{Algo: "pass", Key: "k", Format: "HEX", Text: plain})
	if err != nil || chex != strings.ToUpper(chex) {
		t.Fatalf("HEX encrypt: %q %v", chex, err)
	}
	if got, err := d.Decrypt(CipherReq{Algo: "pass", Key: "k", Format: "HEX", Text: chex}); err != nil || got != plain {
		t.Fatalf("HEX decrypt: %q %v", got, err)
	}
}

func TestSymmetricCiphers(t *testing.T) {
	d := &Dev{}
	cases := []CipherReq{
		{Algo: "aes", Mode: "gcm", Format: "base64", Key: "1234567890123456", IV: "123456789012", Text: "AES-128-GCM 你好"},
		{Algo: "aes", Mode: "cbc", Padding: "pkcs7", Format: "base64", Key: "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f", KeyFmt: "hex", IV: "101112131415161718191a1b1c1d1e1f", IVFmt: "hex", Text: "AES-256-CBC PKCS7"},
		{Algo: "aes", Mode: "ctr", Format: "hex", Key: "123456789012345678901234", IV: "abcdefghijklmnop", Text: "AES-192-CTR 流模式"},
		{Algo: "aes", Mode: "ecb", Padding: "zero", Format: "base64", Key: "1234567890123456", Text: "AES-ECB-Zero"},
		{Algo: "aes", Mode: "cbc", Padding: "none", Format: "hex", Key: "1234567890123456", IV: "abcdefghijklmnop", Text: "Exactly16Bytes!!"},
		{Algo: "sm4", Mode: "cbc", Padding: "pkcs7", Format: "base64", Key: "1234567890123456", IV: "abcdefghijklmnop", Text: "国密 SM4-CBC 测试"},
		{Algo: "sm4", Mode: "gcm", Format: "hex", Key: "1234567890123456", IV: "123456789012", Text: "国密 SM4-GCM 测试"},
		{Algo: "sm4", Mode: "ecb", Padding: "pkcs7", Format: "HEX", Key: "1234567890123456", Text: "SM4-ECB"},
		{Algo: "des", Mode: "cbc", Padding: "pkcs7", Format: "base64", Key: "12345678", IV: "abcdefgh", Text: "DES-CBC 老接口"},
		{Algo: "3des", Mode: "cbc", Padding: "pkcs7", Format: "base64", Key: "1234567890123456", IV: "abcdefgh", Text: "3DES 16字节双倍长密钥"},
		{Algo: "3des", Mode: "ecb", Padding: "pkcs7", Format: "hex", Key: "123456789012345678901234", Text: "3DES 24字节密钥"},
	}
	for _, tc := range cases {
		ct, err := d.Encrypt(tc)
		if err != nil {
			t.Fatalf("%s/%s encrypt: %v", tc.Algo, tc.Mode, err)
		}
		decReq := tc
		decReq.Text = ct
		got, err := d.Decrypt(decReq)
		if err != nil || got != tc.Text {
			t.Fatalf("%s/%s roundtrip got %q err=%v", tc.Algo, tc.Mode, got, err)
		}
	}

	// Non-block-aligned CBC ciphertext must return an error, never panic.
	if _, err := d.Decrypt(CipherReq{Algo: "aes", Mode: "cbc", Key: "1234567890123456", IV: "1234567890123456", Format: "hex", Text: "deadbeef"}); err == nil {
		t.Fatal("unaligned CBC ciphertext did not error")
	}
	if _, err := d.Encrypt(CipherReq{Algo: "aes", Mode: "cbc", Key: "short", IV: "1234567890123456", Text: "x"}); err == nil {
		t.Fatal("bad key length did not error")
	}
}

func TestRSACrypto(t *testing.T) {
	d := &Dev{}
	kp, err := d.GenerateRSA(2048)
	if err != nil {
		t.Fatal(err)
	}
	for _, scheme := range []string{"oaep-sha256", "oaep-sha1", "pkcs1v15"} {
		ct, err := d.RSA(RSAReq{Op: "encrypt", Scheme: scheme, PublicKey: kp.PublicKey, Text: "RSA 加密测试 " + scheme})
		if err != nil {
			t.Fatalf("%s encrypt: %v", scheme, err)
		}
		got, err := d.RSA(RSAReq{Op: "decrypt", Scheme: scheme, PrivateKey: kp.PrivateKey, Text: ct})
		if err != nil || got != "RSA 加密测试 "+scheme {
			t.Fatalf("%s decrypt: %q %v", scheme, got, err)
		}
	}

	// Bare Base64 keys (without PEM header/footer) and private-key-only encrypt/verify.
	barePriv := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(kp.PrivateKey, "-----BEGIN PRIVATE KEY-----", ""), "-----END PRIVATE KEY-----", ""))
	ct, err := d.RSA(RSAReq{Op: "encrypt", PrivateKey: barePriv, Text: "仅私钥提取公钥"})
	if err != nil {
		t.Fatalf("private-only encrypt: %v", err)
	}
	if got, err := d.RSA(RSAReq{Op: "decrypt", PrivateKey: barePriv, Text: ct}); err != nil || got != "仅私钥提取公钥" {
		t.Fatalf("bare private decrypt: %q %v", got, err)
	}

	// Sign & verify
	for _, scheme := range []string{"pkcs1v15-sha256", "pss-sha256"} {
		sig, err := d.RSA(RSAReq{Op: "sign", Scheme: scheme, PrivateKey: kp.PrivateKey, Text: "订单=100&金额=99"})
		if err != nil {
			t.Fatalf("%s sign: %v", scheme, err)
		}
		res, err := d.RSA(RSAReq{Op: "verify", Scheme: scheme, PublicKey: kp.PublicKey, Text: "订单=100&金额=99", Signature: sig})
		if err != nil || res != "ok" {
			t.Fatalf("%s verify: %q %v", scheme, res, err)
		}
		if _, err := d.RSA(RSAReq{Op: "verify", Scheme: scheme, PublicKey: kp.PublicKey, Text: "订单=100&金额=1", Signature: sig}); err == nil {
			t.Fatalf("%s tampered verify succeeded", scheme)
		}
	}
}
