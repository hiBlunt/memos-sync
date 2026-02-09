# Memos Sync (中文版)

Memos Sync 是一个轻量级的 Go 语言编写的服务，通过 Webhook 将 [Memos](https://usememos.com/) 的内容同步到基于 Git 的静态网站生成器（如 Hugo、Hexo 等）。

## 功能特性

- **Webhook 支持**：监听 Memo 的创建、更新和删除事件。
- **图片下载**：自动将附件图片下载到对应的本地目录。
- **标签过滤**：仅同步包含特定标签（如 `#博客`）的 Memo。
- **Git 集成**：可选支持自动执行 Git add、commit 和 push。
- **安全性**：支持基于 Token 的身份验证，确保 Webhook 请求安全。

## 快速开始

1. **克隆仓库**：
   ```bash
   git clone https://github.com/your-username/memos-sync.git
   cd memos-sync
   ```

2. **配置**：
   将 `config.yaml.example` 复制为 `config.yaml` 并根据你的需求进行修改：
   ```bash
   cp config.yaml.example config.yaml
   ```

3. **编译**：
   ```bash
   go build -o memos-sync
   ```

4. **运行**：
   ```bash
   ./memos-sync
   ```

## 配置说明

| 配置项 | 描述 |
|-----|-------------|
| `repo_path` | 你的 Hugo/Hexo 站点根目录路径。 |
| `content_path` | 仓库内用于存放 Memo 的目标目录路径。 |
| `include_tags` | 触发同步所需的标签列表（例如：`#博客`）。 |
| `host` | 服务绑定地址（例如：`0.0.0.0`）。 |
| `port` | 服务监听端口（默认：`8080`）。 |
| `git_auto_push` | 是否在同步后自动推送到远程 Git 仓库。 |
| `tokens` | 用于 Webhook 安全校验的授权 Token 列表。 |

## Memos Webhook 设置

- **Payload URL**: `http://你的服务器IP:8080/webhook`
- **Method**: POST
- **Headers**: `Authorization: Bearer 你的密钥Token`

## 开源协议

本项目采用 MIT 协议。详见 [LICENSE](LICENSE) 文件。
