# Setting up a reMarkable Paper Pro for the apps

**On Windows, a Mac with Apple Silicon or 64-bit Linux you do not need this guide:** [InkFoundry](https://ernster.dev/InkFoundry/)
prepares the tablet and installs the apps you tick. Read
[Keep your documents](#before-you-start-keep-your-documents) first all the same.

This guide does it by hand, from a stock tablet to a running app. It gives the
commands for two of the apps, the colour dashboard
([InkBoard](https://github.com/oernster/InkBoard))
and the newspaper ([Inkquirer](https://github.com/oernster/Inkquirer)); the
others install as the newspaper does. Steps 1 to 6 prepare the tablet
and happen once. Step 7 is per app. Commands run on the computer
you build on: Windows (PowerShell), macOS or Linux (a terminal). Where the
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
(`%USERPROFILE%\.ssh` on Windows, `~/.ssh` on macOS and Linux):

| File | What it is | Who may see it |
|---|---|---|
| `id_ed25519` | the private key: whoever holds it can log in to the tablet as root | nobody; keep it on this computer |
| `id_ed25519.pub` | the public key, which the tablet keeps a copy of | anyone |

Copy the public key onto the tablet, typing the password one last time.
On Windows:

```powershell
Get-Content $env:USERPROFILE\.ssh\id_ed25519.pub | ssh root@10.11.99.1 "mkdir -p /home/root/.ssh && cat >> /home/root/.ssh/authorized_keys"
```

On macOS and Linux:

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

The apps run inside [AppLoad](https://github.com/asivery/rm-appload) 0.6.0,
an extension for [xovi](https://github.com/asivery/xovi) that lets programs
draw in a window on the tablet. Both are community projects, not
reMarkable's. They are installed with
[remagic](https://github.com/maximerivest/remagic), a community installer,
built from a fork of it: remagic's own release installs AppLoad 0.5.3, which
is too old for reMarkable software 3.28 and 3.29, while the
[x-n2o fork](https://github.com/x-n2o/remagic) picks the AppLoad version
that suits the tablet's software. The commands below build the fork at one
fixed commit, the one this guide was tested with, so a later change to the
fork cannot change what you build.

On Windows:

```powershell
git clone https://github.com/x-n2o/remagic.git
```

```powershell
git -C remagic checkout a7dd2ab2f8c4af76cd3b840d3e858a5154eb3d86
```

```powershell
Set-Location remagic\cli
```

```powershell
go build -o remagic.exe .
```

```powershell
.\remagic.exe -host <tablet address> setup
```

```powershell
Set-Location ..\..
```

On macOS and Linux:

```sh
git clone https://github.com/x-n2o/remagic.git
git -C remagic checkout a7dd2ab2f8c4af76cd3b840d3e858a5154eb3d86
cd remagic/cli
go build -o remagic .
./remagic -host <tablet address> setup
cd ../..
```

The last command returns to the folder you started in, ready for step 7.
The fork asks for Go 1.26.4; with an older Go 1.26, Go fetches that version
by itself during the build. Setup asks for the root password once, then:

1. checks the tablet is a Paper Pro in developer mode and reads its software
   version, which decides the AppLoad version;
2. adds your SSH key to the tablet if it is not there already (it uses the
   key from step 4; with none, it makes one with no passphrase);
3. downloads xovi and AppLoad from their authors' releases and installs them
   in `/home/root/xovi`, which AppLoad keeps its apps under, in
   `/home/root/xovi/exthome/appload/`, one folder each;
4. rebuilds the table of the tablet's interface resources that AppLoad hooks
   into, which takes one to two minutes; the tablet's interface restarts
   during it, so leave the tablet alone until setup finishes;
5. installs [xovi-tripletap](https://github.com/rmitchellscott/xovi-tripletap),
   which starts xovi again with three quick presses of the power button;
6. installs a Store app inside AppLoad, which the reMarkablePro apps do not
   need.

If AppLoad stops the tablet's interface from starting, setup puts the stock
interface back by itself. When it reports that setup is complete, open the
menu at the top left of My files: AppLoad is listed there.

### After the tablet restarts

xovi is not running and AppLoad is missing from the menu. Press the power button three times quickly to start it again.

To have AppLoad come back by itself after every restart, get this repository
and run its autostart once. On Windows:

```powershell
git clone https://github.com/oernster/reMarkablePro-common.git
```

```powershell
.\reMarkablePro-common\autostart.ps1 -Tablet <tablet address>
```

On macOS and Linux:

```sh
git clone https://github.com/oernster/reMarkablePro-common.git
./reMarkablePro-common/autostart.sh <tablet address>
```

It adds one small service to the tablet's system partition. The stock
interface shows first, then restarts once with AppLoad about 10 seconds after
the tablet opens its encrypted home folder (measured over two restarts of a
Paper Pro with software 3.29.1.0). It needs no Wi-Fi. If
the interface crashes in its first minute or two with xovi, the stock one is
put back until the next restart. If the tablet goes down within
about 20 seconds of AppLoad starting three times in a row, the next restart
stays stock, then it tries again. The three presses work as before.

To take it out, run it with `-Remove` on Windows; on macOS and Linux put
`remove` after the address.

### After a reMarkable software update

AppLoad does not come back by itself: the autostart starts xovi only on the
software version it was installed for, since xovi set up for one version may
not work on another. Do this once after each update:

1. Check that `ssh root@<tablet address>` still logs in. If it does not, go
   through steps 3 to 5 again.
2. Run remagic's setup again, as its own guide says to after an update. It
   picks the AppLoad version that suits the tablet's new software.
3. Check that AppLoad is in the menu and that your apps open. If one is
   missing, deploy it again (step 7).
4. Run the autostart again, if you use it. It notes the new software version.

On Windows, from the folder that holds both clones:

```powershell
Set-Location remagic\cli
```

```powershell
.\remagic.exe -host <tablet address> setup
```

```powershell
Set-Location ..\..
```

```powershell
.\reMarkablePro-common\autostart.ps1 -Tablet <tablet address>
```

On macOS and Linux:

```sh
cd remagic/cli
./remagic -host <tablet address> setup
cd ../..
./reMarkablePro-common/autostart.sh <tablet address>
```

Run the autostart last: it must not be told the new version is safe before
xovi has been set up for it. No update has been installed on the tablet this
guide was written with, so what one keeps has not been measured.

## 7. Get, build and deploy an app

Clone only the app you want. Its scripts fetch this shared module into the
folder beside it the first time they run, from the same GitHub account the
app was cloned from. A copy already there is used as it is; update it with
`git -C ../reMarkablePro-common pull`.

Each app has its scripts twice: `build.ps1` and `deploy.ps1` for Windows,
`build.sh` and `deploy.sh` for macOS and Linux. They do the same steps and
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

On macOS and Linux:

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

On macOS and Linux:

```sh
git clone https://github.com/oernster/Inkquirer.git
cd Inkquirer
./build.sh
./deploy.sh <tablet address>
```

It needs no settings; see its
[DEVELOPMENT.md](https://github.com/oernster/Inkquirer/blob/main/DEVELOPMENT.md).

A deploy needs a network, even over the cable: it reads the list of published versions first and
refuses a build later than the published one.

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
Close in its corner menu). Then open AppLoad on the tablet and start the app.
The other apps, Anatomica, Chronarium, CurioVault, Infusica, InkBoard, InkBread, InkBrew, InkCacao, InkCosmos, InkDomino, InkEpoch, InkFour, InkFromage, InkFudge, InkGambit, InkGammon, InkGem, InkGo, InkKernel, InkMatter, InkWhisky, Luminarium, Scribarium and WildFolio, install
the same way as The Inkquirer. InkGambit and InkGo take one more step for their
computer player: the README of each says which.

If a new build changes an app's icon, AppLoad may go on showing the old one
until the tablet is restarted.

---

[README.md](README.md) · [DEVELOPMENT.md](DEVELOPMENT.md)
