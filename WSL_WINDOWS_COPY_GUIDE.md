# WSL/Windows File Copy Guide

## The Problem

You're getting errors because:
1. **Git Bash (MINGW64)** uses `/c/Users/...` for Windows paths
2. **WSL** uses `/mnt/c/Users/...` for Windows paths
3. The directory `/mnt/c/Users/kirill/Documents/translation-gateway-lab/` may not exist

## Solutions

### Option 1: Work Entirely in WSL (Recommended) ✅

**You're already in WSL!** The project exists at:
```
~/translation-gateway-lab
```

**Just build from WSL:**
```bash
# In WSL terminal (not Git Bash)
cd ~/translation-gateway-lab
docker compose build translator-api
docker compose up -d
```

### Option 2: Find the Correct Windows Path

If you need to copy from Windows, first find where your project actually is:

**In Git Bash (MINGW64):**
```bash
# Try these paths (Git Bash uses /c/ not /mnt/c/)
ls /c/Users/kirill/Documents/translation-gateway-lab/
# OR
ls /c/Users/kirill/Desktop/translation-gateway-lab/
# OR search for it
find /c/Users/kirill -name "translation-gateway-lab" -type d 2>/dev/null
```

**In WSL:**
```bash
# Try these paths (WSL uses /mnt/c/)
ls /mnt/c/Users/kirill/Documents/translation-gateway-lab/
# OR search for it
find /mnt/c/Users/kirill -name "translation-gateway-lab" -type d 2>/dev/null
```

### Option 3: Copy from Windows Explorer

1. Open Windows Explorer
2. Navigate to your project folder
3. Copy the entire folder
4. In WSL, paste to: `~/translation-gateway-lab/`

Or use Windows Explorer to access WSL:
- Type in address bar: `\\wsl$\Ubuntu\home\kirill\translation-gateway-lab`
- Copy files directly

### Option 4: Use Git (Best for Version Control)

If the project is in a Git repository:
```bash
# In WSL
cd ~
git clone <your-repo-url> translation-gateway-lab
cd translation-gateway-lab
```

## Quick Check: Where Am I?

**Check your current environment:**
```bash
# In Git Bash
echo $SHELL
# Output: /usr/bin/bash (Git Bash)

# In WSL
echo $SHELL
# Output: /bin/bash (WSL)
uname -a
# Shows Linux kernel info
```

## Recommended Workflow

Since you're already in WSL (`\\wsl$\Ubuntu\home\kirill\translation-gateway-lab`):

1. **Open WSL terminal** (not Git Bash)
2. **Navigate to project:**
   ```bash
   cd ~/translation-gateway-lab
   ```
3. **Build and run:**
   ```bash
   docker compose build translator-api
   docker compose up -d
   ```

No copying needed! The project is already in the right place.

