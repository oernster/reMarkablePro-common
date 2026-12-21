# Setting up a reMarkable Paper Pro for the apps

This guide covers everything from a stock tablet to a running app, for both
reMarkablePro apps: the colour dashboard
([InkBoard](https://github.com/oernster/InkBoard))
and the newspaper ([Inkquirer](https://github.com/oernster/Inkquirer)). Steps 1 to 5 prepare the tablet
and happen once. Steps 6 and 7 are per app. Commands run on the computer
you build on: Windows (PowerShell), Linux or macOS (a terminal). Where the
two differ, both are given; a command shown once works the same on all
three.

The steps about developer mode and SSH follow reMarkable's own
[developer mode guide](https://developer.remarkable.com/documentation/developer-mode),
which is the authority if the two ever differ.

## What you need

| What | Why | Where |
|---|---|---|
| A reMarkable Paper Pro | runs the apps | |
| Its USB-C cable | the first connection, before Wi-Fi SSH is on | in the box |
| Go 1.26 | building | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`, `ssh-keygen`) | reaching the tablet | built into Windows 10 and 11, macOS and most Linux distributions |

## Before you start: keep your documents

Step 1 erases the tablet, so anything on it that exists nowhere else is
lost. Choose one of the two ways below, finish it and check the result
**before** step 1. The steps follow reMarkable's support articles
[Transferring files between reMarkable paper tablets](https://support.remarkable.com/s/article/Transferring-files-between-reMarkable-paper-tablets)
and
[About importing and exporting files](https://support.remarkable.com/s/article/Importing-and-exporting-files),
which are the authority if anything here differs.

### With a reMarkable account (the way reMarkable recommends)

Back up:

1. Connect the tablet to Wi-Fi and install any software update (**Menu**,
   **Settings**, **Software**, **Version**, **Check for updates**).
2. Without a Connect subscription, only files opened and synced within the
   last 50 days keep syncing. Open every older document you want to keep so
   it syncs again; with Connect, the whole library syncs.
3. Tap **Menu**, **Settings**, **Cloud**, then **Check sync**; clear any
   errors it reports.
4. Sign in to the reMarkable desktop app, mobile app or web app
   ([app.remarkable.com](https://app.remarkable.com)) with the same account.
   Check that every document, folder and recent change is there. Do not go
   on to step 1 while anything is missing.

Restore, after step 1 has reset the tablet:

1. Follow the setup screens, connect to Wi-Fi and pair the tablet with the
   **same** reMarkable account. If setup was finished without pairing, tap
   **Menu**, **Settings**, **Pair with the reMarkable cloud**.
2. Leave it on Wi-Fi while the documents sync back, then check **My files**.

Developer mode does not prevent this: a tablet in developer mode can be
paired with the reMarkable cloud.

### Without an account: copy the files over USB

Back up:

1. Connect the tablet to the computer with the USB-C cable.
2. On the tablet, go to **Settings**, **General settings**, **Storage** and
   turn on **USB web interface**.
3. On the computer, open a browser at `http://10.11.99.1`.
4. Click **Download** on each document and keep the files somewhere safe.

Restore, after step 1 has reset the tablet: turn on **USB web interface**
again, open `http://10.11.99.1` and drag each file back into the page. It
takes PDF, EPUB and `.rmdoc` files of up to 100 MB each.

## 1. Turn on developer mode

**Read this first.** reMarkable's guide says turning on developer mode
**performs a factory reset: everything on the tablet is erased.** Back up
your documents first, as the section above describes. The
tablet then shows a warning on every start that cannot be removed. Developer
mode stays on until it is turned off again, which needs reMarkable's
[recovery application](https://developer.remarkable.com/documentation/recovery-mode).
Disk encryption stays on.

On the tablet, open **Settings**, then go to **General**, **Paper Tablet**,
**Software**, **Advanced**, **Developer Mode**. Turn it on and let the
tablet reset and restart.

## 2. Find the root password

On the tablet, open **Settings**, then go to **General**, **Help**,
**About**, **Copyrights and Licenses**. Under "General Information" it shows
the user name (`root`) and a randomly generated password. You need the
password once, in step 3. You won't need it again after that.

## 3. Connect over USB the first time

Plug the tablet into the computer with the USB-C cable. A network connection
over the cable appears, with the tablet at `10.11.99.1`:

```powershell
ssh root@10.11.99.1
```

The first time, SSH asks whether to trust the tablet's key: type `yes`. Then
type the password from step 2. You are now at the tablet's shell; type
`exit` to leave it.

## 4. Log in with a key instead of the password

The build and deploy scripts must never stop to ask for a password, so give
the computer a key the tablet trusts. Make one if you have none (press Enter
at each question; a passphrase is optional):

```powershell
ssh-keygen -t ed25519
```

That writes two files in the `.ssh` folder of your home folder
(`%USERPROFILE%\.ssh` on Windows, `~/.ssh` on Linux and macOS):

| File | What it is | Who may see it |
|---|---|---|
| `id_ed25519` | the private key: whoever holds it can log in to the tablet as root | nobody; keep it on this computer |
| `id_ed25519.pub` | the public key, which the tablet keeps a copy of | anyone |

Copy the public key onto the tablet, typing the password one last time.
On Windows:

```powershell
Get-Content $env:USERPROFILE\.ssh\id_ed25519.pub | ssh root@10.11.99.1 "mkdir -p /home/root/.ssh && cat >> /home/root/.ssh/authorized_keys"
```

On Linux and macOS:

```sh
cat ~/.ssh/id_ed25519.pub | ssh root@10.11.99.1 "mkdir -p /home/root/.ssh && cat >> /home/root/.ssh/authorized_keys"
```

It is kept in `/home/root/.ssh/authorized_keys`, on the tablet's home
partition. Check that a command now runs with no password; it answers
`aarch64`:

```powershell
ssh root@10.11.99.1 "uname -m"
```

**Keeping the key for later.** The private key is the only way in without
the password. Keep a copy of `id_ed25519` somewhere private (a password
manager's secure notes or an encrypted drive), never in a repository or an
email. If it is lost, nothing breaks: repeat step 4 with a new key and the
password from step 2.

**Another computer.** Do not copy the private key around. On the new
computer, run `ssh-keygen` there and add its own `.pub` with the same
command; `authorized_keys` holds one line per
computer. To withdraw a computer later, delete its line from that file.

## 5. Turn on SSH over Wi-Fi

SSH over Wi-Fi is off by default. With the cable still in, turn it on with
reMarkable's `rm-ssh-over-wlan` utility:

```powershell
ssh root@10.11.99.1 "rm-ssh-over-wlan on"
```

reMarkable's guide says it sets a flag on the home partition; `off` in
place of `on` turns it off again. Connect the tablet to your Wi-Fi in its
own settings if it isn't already, then read the address it was given:

```powershell
ssh root@10.11.99.1 "ip -4 addr show wlan0"
```

The address follows `inet`, before the `/` (for example `192.168.1.50`). Your
router hands it out and can change it, so reserve that address for the
tablet in the router's settings (often called a DHCP reservation or a fixed
address). Unplug the cable and check the tablet answers over Wi-Fi:

```powershell
ssh root@<tablet address> "uname -m"
```

From here on, `<tablet address>` in every app's instructions means this
address. The USB address `10.11.99.1` keeps working whenever the cable is
plugged in.

## 6. Install xovi and AppLoad

The apps run inside AppLoad 0.6.0, a xovi extension that lets programs draw
in a window on the tablet. Install them by following their own instructions:

- [xovi](https://github.com/asivery/xovi), the extension framework;
- [AppLoad](https://github.com/asivery/rm-appload), the app launcher, which
  keeps its apps in `/home/root/xovi/exthome/appload/`, one folder each;
- optionally [xovi-tripletap](https://github.com/rmitchellscott/xovi-tripletap),
  which starts xovi with three presses of the power button, for example
  after the tablet restarts.

**After a reMarkable software update**, check SSH and AppLoad still work
before deploying: this guide has not measured what an update keeps.

## 7. Get, build and deploy an app

Clone only the app you want. Its scripts fetch this shared module into the
folder beside it the first time they run, from the same GitHub account the
app was cloned from. A copy already there is used as it is; update it with
`git -C ../reMarkablePro-common pull`.

Each app has its scripts twice: `build.ps1` and `deploy.ps1` for Windows,
`build.sh` and `deploy.sh` for Linux and macOS. They do the same steps and
build the same binary.

**The dashboard:**

On Windows:

```powershell
git clone https://github.com/oernster/InkBoard.git
```

```powershell
Set-Location InkBoard
```

```powershell
.\build.ps1
```

```powershell
.\deploy.ps1 -Tablet <tablet address> -SettingsFile <path to your settings.json>
```

On Linux and macOS:

```sh
git clone https://github.com/oernster/InkBoard.git
cd InkBoard
./build.sh
./deploy.sh <tablet address> <path to your settings.json>
```

It needs a settings file with your place in it; see the dashboard's
[DEVELOPMENT.md](https://github.com/oernster/InkBoard/blob/main/DEVELOPMENT.md).

**The newspaper:**

On Windows:

```powershell
git clone https://github.com/oernster/Inkquirer.git
```

```powershell
Set-Location Inkquirer
```

```powershell
.\build.ps1
```

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

On Linux and macOS:

```sh
git clone https://github.com/oernster/Inkquirer.git
cd Inkquirer
./build.sh
./deploy.sh <tablet address>
```

It needs no settings; see its
[DEVELOPMENT.md](https://github.com/oernster/Inkquirer/blob/main/DEVELOPMENT.md).

The build runs the tests first and builds nothing if they fail; it takes
about two minutes. Check a step worked by its exit code, which is 0 on
success:

```powershell
.\build.ps1; "BUILD=$LASTEXITCODE"
```

```sh
./build.sh; echo "BUILD=$?"
```

Close an app on the tablet before deploying a new build over it (each has
Close in its corner menu). Then open AppLoad on the tablet and start
InkBoard or The Inkquirer.

---

[README.md](README.md) · [DEVELOPMENT.md](DEVELOPMENT.md)
