# Kamera Bul

*[Türkçe](README.md)*

A desktop app that checks **whether there is a camera on the network you're connected to** in a hotel, Airbnb or rental. It shows suspicious devices with the reasons, and helps you locate them in the room. Runs on Windows, macOS and Linux without installation. The interface is in English and Turkish.

![Scan result](docs/img/sonuc.png)
*Screenshots are from a test network of simulated devices.*

> **Important:** Seeing no camera on the network does **not** prove the room has none. Cameras that record to a memory card, use a SIM or sit on another network can't be found. That's why the app also has a room checklist.

## Download

[**Get the latest release**](../../releases/latest)

| Your computer | File |
|---|---|
| Windows 10/11, Intel or AMD (most PCs) | `KameraBul-Windows-Intel-ve-AMD.zip` |
| Windows 11, Snapdragon | `KameraBul-Windows-Snapdragon.zip` |
| Mac, M1 or later (macOS 13+) | `KameraBul-Mac-M-serisi.zip` |
| Mac, Intel (macOS 13+) | `KameraBul-Mac-Intel.zip` |
| Linux, Intel or AMD | `KameraBul-Linux-Intel-ve-AMD.zip` |
| Linux, 64-bit ARM | `KameraBul-Linux-ARM.zip` |

The packages aren't signed with a paid developer certificate, so your system warns you the first time.

- **Windows:** Extract the zip and open `KameraBul.exe`. If warned, choose **More info > Run anyway**. Allow it through the firewall if asked.
- **macOS:** Move `Kamera Bul` to Applications and open it. If blocked, allow it in **System Settings > Privacy & Security**. Approve the "local network" permission.
- **Linux:** Extract and run `./kamerabul`. Needs a desktop environment.

## How to use it

1. **Scan.** Join the Wi-Fi where you're staying, turn off any VPN and press **Start scan**. Only scan networks you're allowed to.
2. **Read the result.** *Probably a camera* and *Suspicious* need a closer look. *Couldn't tell* could be a smart plug or a camera. Select a device to see each finding, its technical detail and whether the device said so, we observed it or it's a guess.
3. **Locate it.** Press **Locate it**, unplug what you suspect, and the app tells you whether that device left the network. It follows the device by MAC address, so it still works if the IP changes. Cameras that make up a new MAC on every start are recognised by their ports and replies. Don't unplug the router.
4. **Check the room by hand**, even if nothing shows up.
5. **If you find a camera:** don't damage it, photograph it, save the report, check whether the listing mentions it. If it's in a private space, leave and report it to the platform and the police.

A camera in the list isn't necessarily in your room: it may be a lawful one at the entrance or a neighbour's.

Shortcuts: `F5` scans, `Esc` stops. Without a window: `kamerabul --cli` (add `-v` for the log).

## Privacy

No account, ads or telemetry. Results stay on your computer. It doesn't try passwords or open camera feeds. Reports contain IP and MAC addresses, so remove them before posting publicly.

## Test status

Everything was tested on Linux (Intel/AMD) against simulated devices. Scanning and the unplug test were tested on a real Windows PC (Intel/AMD) with a real Anyka camera that changes its IP and MAC address on every start (1.0.1). Linux ARM was tested only without a window, on an emulated CPU. On macOS (Apple silicon) an automated test opens the window and its pages, but no real network scan was tested. Windows on Snapdragon and Intel Macs were not tested. It has not yet been widely tested with real cameras.

## Development and licence

Needs Go 1.27 or later: `go run .`, `go test ./...`, `./build.sh`. See the [developer guide](docs/GELISTIRME.md) (Turkish), [SECURITY.md](SECURITY.md) and [CHANGELOG.md](CHANGELOG.md).

[MIT](LICENSE). Bundled components: [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt). Not affiliated with any brand mentioned.
