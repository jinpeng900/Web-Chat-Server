# 客户端

这个目录是纯客户端桌面软件部分。

客户端只连接聊天服务端，不启动 Go 后端，不需要 MySQL，也不需要 Redis。

## 目录

```text
桌面客户端源码/    Electron 客户端源码
打包产物/          已打包好的 Linux AppImage 和客户端配置
```

## 运行 Linux 客户端

```bash
cd 打包产物
chmod +x ChatClient-0.1.0.AppImage
./ChatClient-0.1.0.AppImage
```

如果遇到 Electron sandbox 权限问题：

```bash
./ChatClient-0.1.0.AppImage --no-sandbox
```

## 配置服务端地址

配置文件：

```text
打包产物/client.env
```

当前配置：

```env
CHAT_CLIENT_URLS=http://127.0.0.1:18081/,http://10.0.41.254:18081/
```

含义：

```text
先尝试本机服务
再尝试局域网服务端
```

如果服务端 IP 变化，修改为：

```env
CHAT_CLIENT_URLS=http://新的服务端IP:18081/
```

## 注意

- 客户端必须能访问服务端地址。
- 服务端要监听 `0.0.0.0:18081`，局域网其他电脑才能访问。
- 客户端本身不保存数据库数据。
