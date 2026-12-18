// 开发工具「加密解密」: 口令加密、AES、SM4、RSA 生成密钥对与加解密/签名验签往返。
(async () => {
  const out = {};
  try {
  const wait = (ms) => new Promise((r) => setTimeout(r, ms));
  document.querySelector('.nav-item[data-id="dev"]').click();
  for (let i = 0; i < 40 && !document.querySelector('.dv-tabs [data-tab="crypto"]'); i++) await wait(100);
  document.querySelector('.dv-tabs [data-tab="crypto"]').click();
  await wait(150);

  const type = (sel, v) => {
    const el = document.querySelector(sel);
    el.value = v;
    el.dispatchEvent(new Event("input", { bubbles: true }));
  };
  const click = async (sel, ms = 200) => {
    document.querySelector(sel).click();
    await wait(ms);
  };

  // 口令加密
  await click('[data-ckind="pass"]');
  await click('[data-do="gen-pass"]', 50);
  type(".dv-in", "口令加密测试 123");
  await click('[data-do="enc"]');
  out.passEncLen = document.querySelector(".dv-out").value.length;
  await click('[data-do="use"]', 50);
  await click('[data-do="dec"]');
  out.passBack = document.querySelector(".dv-out").value;
  await click('[data-do="clear"]', 50);
  type(".dv-c-pass", "");

  // AES-256-CBC
  await click('[data-ckind="aes"]');
  await click('[data-do="gen-key"]', 50);
  await click('[data-do="gen-iv"]', 50);
  out.aesBadge = document.querySelector(".dv-c-keylen").textContent;
  type(".dv-in", "AES-CBC 往返");
  await click('[data-do="enc"]');
  await click('[data-do="use"]', 50);
  await click('[data-do="dec"]');
  out.aesBack = document.querySelector(".dv-out").value;
  await click('[data-do="clear"]', 50);
  type(".dv-c-key", "");
  type(".dv-c-iv", "");

  // SM4
  await click('[data-ckind="sm4"]');
  await click('[data-do="gen-key"]', 50);
  await click('[data-do="gen-iv"]', 50);
  type(".dv-in", "国密 SM4 往返");
  await click('[data-do="enc"]');
  await click('[data-do="use"]', 50);
  await click('[data-do="dec"]');
  out.sm4Back = document.querySelector(".dv-out").value;
  await click('[data-do="clear"]', 50);
  type(".dv-c-key", "");
  type(".dv-c-iv", "");

  // RSA
  await click('[data-ckind="rsa"]');
  await click('[data-do="clear-pub"]', 20);
  await click('[data-do="clear-priv"]', 20);
  document.querySelector('[data-do="rsa-gen"]').click();
  for (let i = 0; i < 50 && !document.querySelector(".dv-rsa-pub").value; i++) await wait(100);
  type(".dv-in", "RSA OAEP 与签名测试");
  await click('[data-do="rsa-enc"]');
  await click('[data-do="use"]', 50);
  await click('[data-do="rsa-dec"]');
  out.rsaBack = document.querySelector(".dv-out").value;
  type(".dv-in", "订单签名原文");
  await click('[data-do="rsa-sign"]');
  await click('[data-do="rsa-verify"]');
  out.rsaVerify = (document.querySelector(".dv-rsa-msg") || document.querySelectorAll(".dv-msg")[1]).textContent;
  await click('[data-do="clear"]', 50);
  await click('[data-do="clear-pub"]', 20);
  await click('[data-do="clear-priv"]', 20);

  await click('[data-ckind="pass"]', 50);
  return JSON.stringify(out);
  } catch (e) {
    return JSON.stringify({ err: String(e.stack || e), out });
  }
})();
