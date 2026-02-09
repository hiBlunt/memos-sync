# Memos Sync

Memos Sync is a lightweight Go-based service that synchronizes [Memos](https://usememos.com/) content to a Git-based static site generator (like Hugo, Hexo, etc.) via webhooks.

## Features

- **Webhook Support**: Listens for memo creation, update, and deletion events.
- **Image Downloading**: Automatically downloads attached images to the corresponding local directory.
- **Tag Filtering**: Only synchronizes memos containing specific tags.
- **Git Integration**: Optional automatic Git add, commit, and push.
- **Secure**: Supports token-based authentication for webhook requests.

## Setup

1. **Clone the repository**:
   ```bash
   git clone https://github.com/your-username/memos-sync.git
   cd memos-sync
   ```

2. **Configure**:
   Copy `config.yaml.example` to `config.yaml` and edit it with your settings:
   ```bash
   cp config.yaml.example config.yaml
   ```

3. **Build**:
   ```bash
   go build -o memos-sync
   ```

4. **Run**:
   ```bash
   ./memos-sync
   ```

## Configuration

| Key | Description |
|-----|-------------|
| `repo_path` | Path to your Hugo/Hexo site repository. |
| `content_path` | Target directory within the repo for memos. |
| `include_tags` | List of tags required to trigger a sync (e.g., `#博客`). |
| `host` | Server binding address (e.g., `0.0.0.0`). |
| `port` | Server listening port (default: `8080`). |
| `git_auto_push` | Whether to automatically push changes to remote Git. |
| `tokens` | List of authorized API tokens for webhook security. |

## Memos Webhook Configuration

- **Payload URL**: `http://your-server-ip:8080/webhook`
- **Method**: POST
- **Headers**: `Authorization: Bearer your-secret-token`

## License

MIT License. See [LICENSE](LICENSE) for details.
