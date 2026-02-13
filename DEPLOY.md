# Deployment Guide (Universal Binary)

Since you cannot run Docker or Systemd, here is the simplest way to deploy your app on **any** Linux server.

## 1. Build the Binary (On Windows)

Open **PowerShell** and run:

```powershell
$Env:CGO_ENABLED = "0"
$Env:GOOS = "linux"
$Env:GOARCH = "amd64"
go build -o ssh-portfolio .
```

You will see a file named `ssh-portfolio` appear.

## 2. Upload to Server

Upload the binary using `scp`:

```powershell
ssh user@your-server-ip "mkdir -p ~/tui-portfolio"
scp ssh-portfolio user@your-server-ip:~/tui-portfolio/
```

## 3. Run the App

SSH into your server: `ssh user@your-server-ip`

First, make it executable:
```bash
chmod +x ~/tui-portfolio/ssh-portfolio
```

### Option A: Using `tmux` (Recommended)
This is best because you can "detach" and leave it running, then "attach" later to see logs.

1.  **Start session:** `tmux new -s portfolio`
2.  **Run app:** `~/tui-portfolio/ssh-portfolio`
3.  **Detach:** Press `Ctrl+B`, then release and press `D`.
    *   The app is now running in the background.
4.  **Re-attach:** `tmux attach -t portfolio`

### Option B: Using `nohup` (No tools needed)
If you don't have tmux, use this built-in command.

1.  **Start:**
    ```bash
    cd ~/tui-portfolio
    nohup ./ssh-portfolio > portfolio.log 2>&1 &
    ```
2.  **Check if running:** `ps aux | grep ssh-portfolio`
3.  **Stop:** `pkill ssh-portfolio`

## 4. Firewall

Ensure port `8301` is open on your cloud provider firewall (and `ufw` if used).

```bash
sudo ufw allow 8301/tcp
```

