# Complete Setup Guide: Debian VM, Docker Compose & GitHub Self-Hosted Runner

This guide documents the complete process for provisioning a minimal Debian virtual machine from scratch, configuring SSH, user permissions, Docker Engine, non-interactive Git credentials, a two-stage Go test and Docker Compose CI/CD pipeline, and preparing the VM for clean OVA export and deployment on another PC.

---

## 1. Virtual Machine Hardware & Network Prerequisites

Before installing software inside the guest OS, configure the VM resources in VirtualBox (while the VM is powered off) so Docker builds (Go compilation + Vite/SvelteKit bundling) do not stall or swap to disk:

1. **CPU & Memory (`Settings > System`):**
   - **Base Memory:** At least **4096 MB (4 GB)** (6144 MB recommended if the host has 16 GB+ RAM).
   - **Processors:** **2 to 4 CPU cores** (Go compiles packages in parallel across available cores; 1 core serializes builds and causes severe slowdowns).
2. **Networking (`Settings > Network`):**
   - **Bridged Adapter:** Gives the VM its own IP address on your local network (ideal for accessing the VM directly from your host PC browser and allowing the GitHub runner to reach `github.com` automatically after moving the VM).
   - **NAT (Alternative):** If using NAT, configure Port Forwarding rules (`Host Port 80 -> Guest Port 80` and `Host Port 2222 -> Guest Port 22`).

---

## 2. Base System Setup: `sudo`, `nano`, `git`, `curl`, and SSH

A minimal Debian installation (netinst without a desktop environment) does not include `sudo` by default and requires activating the `root` account first.

### 2.1 Install Core Packages & Grant `sudo` Access
Log in via the VM console as your regular user (e.g., `sebadmin`), then switch to `root`:

```bash
su -
# Enter the root password configured during Debian installation
```

Update package indexes, install essential utilities, and add your user to the `sudo` group:

```bash
apt update && apt upgrade -y
apt install -y sudo nano git curl ca-certificates openssh-server

# Replace 'sebadmin' with your actual non-root username
usermod -aG sudo sebadmin
```

Exit `root` and open a fresh login shell so your session loads the new `sudo` group membership (Linux only applies new group assignments to new login sessions):

```bash
exit
su - sebadmin
# Enter sebadmin's password
```

Verify `sudo` works:
```bash
groups       # Output must include 'sudo'
sudo -v      # Should succeed without errors
```

### 2.2 Enable and Verify SSH Access
Working over SSH from your host terminal allows copy-pasting long commands, tokens, and `.env` files cleanly.

1. Ensure the SSH daemon is enabled on boot and running:
   ```bash
   sudo systemctl enable --now ssh
   sudo systemctl status ssh
   ```
2. Find the VM's IP address:
   ```bash
   ip -4 addr show | grep inet
   ```
3. Connect from your host machine (Pop!_OS or Windows PowerShell/Terminal):
   ```bash
   ssh sebadmin@<VM_IP_ADDRESS>
   ```

---

## 3. Install Docker Engine & Docker Compose v2

Install Docker from Docker's official Debian repository rather than Debian's older bundled packages so you get the current `docker compose` v2 plugin.

### 3.1 Add Docker's Official GPG Key & Repository
```bash
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL [https://download.docker.com/linux/debian/gpg](https://download.docker.com/linux/debian/gpg) -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc

echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] [https://download.docker.com/linux/debian](https://download.docker.com/linux/debian) \
  $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | \
  sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

sudo apt update
```

### 3.2 Install Docker Packages
```bash
sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
```

### 3.3 Configure Non-Root Permissions & Auto-Start on Boot
The GitHub Actions runner executes as your non-root user (`sebadmin`), so Docker must run without `sudo` prompts and start automatically whenever the VM boots:

```bash
sudo systemctl enable --now docker
sudo usermod -aG docker $USER
newgrp docker
```

Verify Docker and Compose without `sudo`:
```bash
docker --version
docker compose version
docker run --rm hello-world
```

---

## 4. Prepare the Deployment Directory & Clone the Repository

Keeping the repository in a persistent system path (`/opt/waterman`) ensures Docker Compose uses a consistent project name, preserves PostgreSQL and media volumes across deployments, and retains your `.env` file.

### 4.1 Create `/opt/waterman` with Proper Ownership
```bash
sudo mkdir -p /opt/waterman
sudo chown -R $USER:$USER /opt/waterman
```
*(Important: Always run `sudo chown -R $USER:$USER /opt/waterman` if any `root` command ever creates or modifies files inside `/opt/waterman`; otherwise `nano` will warn `[ File '.env' is unwritable ]` and `git fetch` in CI/CD will fail with permission errors).*

### 4.2 Generate a Read-Only Fine-Grained Personal Access Token (PAT)
Because GitHub does not allow account passwords for HTTPS Git operations—and the self-hosted runner needs non-interactive access to a private repository:

1. On GitHub, go to **Settings > Developer settings > Personal access tokens > Fine-grained tokens > Generate new token**.
2. Name the token (e.g., `waterman-vm-deploy`) and set an expiration covering your project timeline.
3. Under **Repository access**, select **Only select repositories** and choose `waterman`.
4. Under **Permissions > Repository permissions**, set **Contents** to **Read-only**.
5. Click **Generate token** and copy the `github_pat_...` string.

### 4.3 Clone the Repository & Configure Local Non-Interactive Credentials
Clone the repository into `/opt/waterman`:

```bash
git clone [https://github.com/CrimsomDuke/waterman.git](https://github.com/CrimsomDuke/waterman.git) /opt/waterman
# Username: CrimsomDuke
# Password: <paste your github_pat_... token>
```

Because `systemd` services (such as the GitHub Actions runner) sometimes execute without `$HOME` resolved to `/home/sebadmin`, configure a **repository-local** credential store inside `/opt/waterman/.git/` so `git fetch` always finds the token regardless of environment variables:

```bash
cd /opt/waterman

# Point the repo-local credential helper directly to a file inside .git/
git config --local credential.helper 'store --file=/opt/waterman/.git/.git-credentials'

# Write credentials and restrict file permissions
printf "https://%s:%s@github.com\n" "<YOUR_USERNAME>" "<YOUR_GITHUB_PAT>" > /opt/waterman/.git/.git-credentials
chmod 600 /opt/waterman/.git/.git-credentials
```
*(Files inside `.git/` are ignored by Git and untouched by `git reset --hard`, so this credential file persists safely across every deployment).*

Verify non-interactive authentication (simulating the exact environment of the CI runner):
```bash
GIT_TERMINAL_PROMPT=0 git fetch origin master
```
It must finish cleanly with zero prompts.

---

## 5. Configure `.env`, Reverse Proxy & Initialize the Docker Stack

### 5.1 Create `/opt/waterman/.env`
Copy the example template and populate your secrets and service URLs before starting any containers (database seeders like `SEED_ADMIN_PASSWORD` only run once when the PostgreSQL volume is initialized for the first time):

```bash
cd /opt/waterman
cp .env.example .env
nano .env
```

Key configuration rules for Dockerized Nginx routing and internal vs. public URL separation:
- **Browser-facing URLs must be relative** so they work identically across `localhost`, LAN IPs, and exported demo VMs without CORS or origin mismatches:
  ```env
  PUBLIC_WATERMAN_API_URL=
  PUBLIC_MGS_API_URL=/media
  MGS_PUBLIC_URL=/media
  ```
- **Service-to-service URLs must use internal Docker Compose service names** (used by `business-logic-service` for outbound `POST`/`DELETE` requests to MGS, while JSON responses return `MEDIA_PUBLIC_URL=/media`):
  ```env
  MEDIA_GATEWAY_URL=http://media_service:5001
  MEDIA_PUBLIC_URL=/media
  ```
- **Verify resolved variables before starting containers:**
  ```bash
  docker compose config
  ```

### 5.2 Build & Start the Containers
```bash
cd /opt/waterman
docker compose up -d --build
docker compose ps
```
*(Note: Ensure database containers have `restart: unless-stopped` in `docker-compose.yml` so they recover automatically across VM reboots. If you ever change database seed credentials after the initial boot on a fresh dev VM, wipe the volumes and re-seed with `docker compose down -v && docker compose up -d --build`).*

---

## 6. Install & Configure the GitHub Self-Hosted Runner

Installing the runner as a `systemd` service ensures it starts automatically on boot and reconnects to GitHub whenever the VM is restarted or imported onto another PC.

### 6.1 Download & Register the Runner
1. On GitHub, open **Settings > Actions > Runners > New self-hosted runner**.
2. Select **Linux** and **x64**.
3. Run the commands inside your Debian VM as `sebadmin` (never as `root`):

```bash
mkdir -p ~/actions-runner && cd ~/actions-runner

# 1. Download and extract (use the exact tarball URL shown on GitHub's runner setup page)
curl -o actions-runner-linux-x64.tar.gz -L [https://github.com/actions/runner/releases/download/v2.321.0/actions-runner-linux-x64-2.321.0.tar.gz](https://github.com/actions/runner/releases/download/v2.321.0/actions-runner-linux-x64-2.321.0.tar.gz)
tar xzf ./actions-runner-linux-x64.tar.gz

# 2. Register the runner with custom labels (paste your exact token from GitHub)
./config.sh \
  --url [https://github.com/CrimsomDuke/waterman](https://github.com/CrimsomDuke/waterman) \
  --token <YOUR_RUNNER_REGISTRATION_TOKEN> \
  --name waterman-debian-vm \
  --labels self-hosted,linux,waterman \
  --unattended
```

### 6.2 Install & Start the `systemd` Service
```bash
cd ~/actions-runner
sudo ./svc.sh install
sudo ./svc.sh start
sudo ./svc.sh status
```
Confirm that `sudo ./svc.sh status` reports `Active: active (running)` and that **Settings > Actions > Runners** on GitHub displays `waterman-debian-vm` with a green **Idle** badge and the `waterman` label.

### 6.3 Troubleshooting a Stuck Self-Hosted Runner Job
If a workflow job ever hangs during `Post job cleanup` (for example on `git submodule foreach`) and cannot be cancelled from the GitHub UI, restart the worker service and remove any stale Git lock files:

```bash
cd ~/actions-runner
sudo ./svc.sh stop
pkill -f Runner.Worker || true
find ~/actions-runner/_work/waterman -name "*.lock" -delete
sudo ./svc.sh start
sudo ./svc.sh status
```

---

## 7. GitHub Actions CI/CD Workflow (`.github/workflows/deploy.yml`)

Create `.github/workflows/deploy.yml` in your repository with two stages (`test` → `deploy`):
- **`test`:** Runs the Go unit test suites for both `business-logic-service` and `media-gateway-service` inside isolated Go containers (no host Go toolchain required), with `submodules: false` to prevent post-job git cleanup hangs.
- **`deploy`:** Executes only if `test` passes, pulling changes into `/opt/waterman`, rebuilding changed images, and preserving database and media volumes.

```yaml
name: Deploy Waterman Stack

on:
  push:
    branches:
      - master

jobs:
  test:
    name: Run Go Unit Tests
    runs-on: [self-hosted, linux, waterman]
    steps:
      - name: Checkout repository
        uses: actions/checkout@v4
        with:
          submodules: false
          clean: true

      - name: Test business-logic-service
        run: docker run --rm -v "$PWD":/workspace -w /workspace/business-logic-service golang:1.23-alpine go test ./...

      - name: Test media-gateway-service
        run: docker run --rm -v "$PWD":/workspace -w /workspace/media-gateway-service golang:1.23-alpine go test ./...

  deploy:
    name: Deploy to Production VM
    needs: test
    runs-on: [self-hosted, linux, waterman]
    steps:
      - name: Pull latest changes in /opt/waterman
        working-directory: /opt/waterman
        run: |
          git fetch origin master
          git reset --hard origin/master

      - name: Rebuild and restart Docker Compose stack
        working-directory: /opt/waterman
        run: |
          docker compose up -d --build --remove-orphans
          docker image prune -f

      - name: Verify running containers
        working-directory: /opt/waterman
        run: docker compose ps
```

---

## 8. Checklist Before Exporting & Moving the VM (OVA)

1. **Do NOT run `./config.sh remove`:** Leaving the runner configured preserves its credentials and `systemd` service inside the virtual disk so it reconnects automatically on the new host PC.
2. **Verify auto-start services & cold reboot resilience:**
   ```bash
   sudo systemctl is-enabled docker
   sudo systemctl is-enabled ssh
   cd ~/actions-runner && sudo ./svc.sh status
   ```
3. **Prune unused Docker layers and apt caches** to minimize `.ova` file size:
   ```bash
   docker system prune -f
   sudo apt-get clean
   ```
4. **Clean shutdown before export** (never export from a saved/paused state):
   ```bash
   sudo shutdown -h now
   ```
5. **Eject mounted `.iso` optical drives in VirtualBox before exporting:**
   - Open **Settings > Storage**.
   - Click any `VBoxGuestAdditions.iso` optical drive entries and select **Remove Disk from Virtual Drive** (or **Remove Attachment** on the optical drive itself). **Do not** remove your `.vdi` virtual hard disk.
6. **Export to `.ova` (`File > Export Appliance...`):**
   - Select the powered-off VM and choose **Open Virtualization Format 2.0** (`.ova`).
   - Set **MAC Address Policy** to **Include only NAT network adapter MAC addresses** to prevent network interface renaming issues on the target Windows PC.
7. **On the destination PC:** Import the `.ova`, verify the network adapter is set to **Bridged Adapter** (or NAT with port forwarding), power on the VM, and access the portals via `http://<VM_IP_ADDRESS>/`.