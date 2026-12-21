# Setting up a reMarkable Paper Pro for the apps

This guide covers everything from a stock tablet to a running app, for both
reMarkablePro apps: the colour dashboard
([reMarkablePro-dashboard](https://github.com/oernster/reMarkablePro-dashboard))
and the newspaper ([Inkquirer](https://github.com/oernster/Inkquirer)). Steps 1 to 5 prepare the tablet
and happen once. Steps 6 and 7 are per app. Every command is PowerShell on
the computer you build on.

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
| OpenSSH client (`ssh`, `scp`, `ssh-keygen`) | reaching the tablet | built into Windows 10 and 11 |

## 1. Turn on developer mode

**Read this first.** reMarkable's guide says turning on developer mode
**performs a factory reset: everything on the tablet is erased.** Sync your
notebooks to the reMarkable cloud or copy them off before you start. The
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

That writes two files in `%USERPROFILE%\.ssh`:

| File | What it is | Who may see it |
|---|---|---|
| `id_ed25519` | the private key: whoever holds it can log in to the tablet as root | nobody; keep it on this computer |
| `id_ed25519.pub` | the public key, which the tablet keeps a copy of | anyone |

Copy the public key onto the tablet, typing the password one last time:

```powershell
Get-Content $env:USERPROFILE\.ssh\id_ed25519.pub | ssh root@10.11.99.1 "mkdir -p /home/root/.ssh && cat >> /home/root/.ssh/authorized_keys"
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
`Get-Content ... | ssh ...` command; `authorized_keys` holds one line per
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
`git -C ..\reMarkablePro-common pull`.

**The dashboard:**

```powershell
git clone https://github.com/oernster/reMarkablePro-dashboard.git
```

```powershell
Set-Location reMarkablePro-dashboard
```

```powershell
.\build.ps1
```

```powershell
.\deploy.ps1 -Tablet <tablet address> -SettingsFile <path to your settings.json>
```

It needs a settings file with your place in it; see the dashboard's
[DEVELOPMENT.md](https://github.com/oernster/reMarkablePro-dashboard/blob/main/DEVELOPMENT.md).

**The newspaper:**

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

It needs no settings; see its
[DEVELOPMENT.md](https://github.com/oernster/Inkquirer/blob/main/DEVELOPMENT.md).

`build.ps1` runs the tests first and builds nothing if they fail; it takes
about two minutes. Check a step worked by its exit code, which is 0 on
success:

```powershell
.\build.ps1; "BUILD=$LASTEXITCODE"
```

Close an app on the tablet before deploying a new build over it (each has
Close in its corner menu). Then open AppLoad on the tablet and start
Dashboard or The Inkquirer.

---

[README.md](README.md) · [DEVELOPMENT.md](DEVELOPMENT.md)
