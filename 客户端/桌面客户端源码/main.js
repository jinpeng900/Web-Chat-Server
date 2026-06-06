const { app, BrowserWindow, dialog } = require("electron");
const fs = require("fs");
const http = require("http");
const https = require("https");
const path = require("path");

let mainWindow = null;

function appRoot() {
  return app.isPackaged ? process.resourcesPath : __dirname;
}

function configPath() {
  const external = path.join(path.dirname(app.getPath("exe")), "client.env");
  if (fs.existsSync(external)) {
    return external;
  }
  return path.join(appRoot(), "client.env");
}

function readClientURLs() {
  const envValue = process.env.CHAT_CLIENT_URLS || process.env.CHAT_REMOTE_URL || "";
  const fileValue = readEnvValue(configPath(), "CHAT_CLIENT_URLS") || readEnvValue(configPath(), "CHAT_REMOTE_URL");
  const raw = envValue || fileValue || "http://127.0.0.1:18081/";
  return raw.split(",").map((item) => normalizeURL(item)).filter(Boolean);
}

function readEnvValue(filePath, key) {
  try {
    const lines = fs.readFileSync(filePath, "utf8").split(/\r?\n/);
    const prefix = `${key}=`;
    for (const line of lines) {
      const trimmed = line.trim();
      if (!trimmed || trimmed.startsWith("#")) {
        continue;
      }
      if (trimmed.startsWith(prefix)) {
        return trimmed.slice(prefix.length).trim().replace(/^["']|["']$/g, "");
      }
    }
  } catch (_err) {
    return "";
  }
  return "";
}

function normalizeURL(value) {
  const trimmed = String(value || "").trim();
  if (!trimmed) {
    return "";
  }
  return trimmed.endsWith("/") ? trimmed : `${trimmed}/`;
}

function checkURL(url, timeoutMs) {
  return new Promise((resolve) => {
    let parsed;
    try {
      parsed = new URL(url);
    } catch (_err) {
      resolve(false);
      return;
    }
    const client = parsed.protocol === "https:" ? https : http;
    const req = client.request(url, { method: "HEAD", timeout: timeoutMs }, (res) => {
      res.resume();
      resolve(res.statusCode >= 200 && res.statusCode < 500);
    });
    req.on("timeout", () => {
      req.destroy();
      resolve(false);
    });
    req.on("error", () => resolve(false));
    req.end();
  });
}

async function chooseServerURL(urls) {
  for (const url of urls) {
    if (await checkURL(url, 1200)) {
      return url;
    }
  }
  return "";
}

function errorHTML(urls) {
  const list = urls.map((url) => `<li><code>${escapeHTML(url)}</code></li>`).join("");
  return [
    "<!doctype html>",
    "<html><head><meta charset=\"utf-8\"><title>ChatClient</title>",
    "<style>body{font-family:Arial,sans-serif;margin:48px;background:#f7f1e8;color:#18212a}code{background:#fff;padding:2px 6px;border-radius:4px}</style>",
    "</head><body>",
    "<h1>连接聊天服务器失败</h1>",
    "<p>客户端不会启动本机服务，只会连接配置中的服务器地址。</p>",
    "<p>已尝试：</p>",
    `<ul>${list}</ul>`,
    `<p>配置文件：<code>${escapeHTML(configPath())}</code></p>`,
    "<p>请确认服务器已启动，端口已开放，并且地址可从本机访问。</p>",
    "</body></html>"
  ].join("");
}

function escapeHTML(value) {
  return String(value || "").replace(/[&<>"']/g, (ch) => ({
    "&": "&amp;",
    "<": "&lt;",
    ">": "&gt;",
    "\"": "&quot;",
    "'": "&#39;"
  }[ch]));
}

async function createWindow() {
  mainWindow = new BrowserWindow({
    width: 1180,
    height: 800,
    minWidth: 960,
    minHeight: 640,
    title: "ChatClient",
    webPreferences: {
      preload: path.join(__dirname, "preload.js"),
      nodeIntegration: false,
      contextIsolation: true
    }
  });

  const urls = readClientURLs();
  const selected = await chooseServerURL(urls);
  if (!selected) {
    await mainWindow.loadURL("data:text/html;charset=utf-8," + encodeURIComponent(errorHTML(urls)));
    return;
  }
  await mainWindow.loadURL(selected);
}

app.whenReady().then(() => {
  createWindow().catch((err) => {
    dialog.showErrorBox("ChatClient 启动失败", err.message || String(err));
    app.quit();
  });
});

app.on("window-all-closed", () => {
  app.quit();
});
