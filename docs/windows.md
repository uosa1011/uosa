# UOSA on Windows

Hub and Agent are written in Go and can be built for Windows. Linux systemd unit files are not needed on Windows: the installer creates `.exe` files and `.cmd` launchers.

> Windows artifacts and the PowerShell installer are checked on the development machine with PowerShell 7.4.6. Runtime validation on a physical Windows host and real GPU/PAIR inference remain separate acceptance checks.

## 1. Prerequisites

You need:

- Windows 10/11 64-bit;
- Go 1.22 or newer, added to `PATH`;
- PowerShell 5.1+ (already included in Windows) or PowerShell 7+;
- optional Ollama for Windows for inference.

Check Go:

```powershell
go version
```

Copy the project folder to Windows, for example to `C:\UOSA`. Open PowerShell in that folder.

## 2. Install Hub and Agent

```powershell
powershell -ExecutionPolicy Bypass -File .\install-windows.ps1
```

By default, binaries and launchers are installed in:

```text
%LOCALAPPDATA%\UOSA
```

For a different directory:

```powershell
.\install-windows.ps1 -InstallDir "C:\UOSA\bin"
```

For Windows ARM64:

```powershell
.\install-windows.ps1 -Architecture arm64
```

The installer builds `uosa-hub.exe` and `uosa-agent.exe` and creates:

- `start-uosa-hub.cmd`;
- `start-uosa-agent.cmd`.

## 3. Configure the API key and persistent files

Open both `.cmd` files in a text editor. Set the same `UOSA_HUB_API_KEY` in the Hub and Agent launchers. For example:

```bat
set "UOSA_HUB_API_KEY=replace-with-a-long-random-secret"
```

The Hub launcher uses `hub-state.json` next to the `.exe` by default; the Agent launcher uses `agent-outbox.json`. Do not delete these files if you need to preserve jobs and the outbox after restart.

## 4. Start the services

In the first terminal:

```powershell
& "$env:LOCALAPPDATA\UOSA\start-uosa-hub.cmd"
```

In the second terminal:

```powershell
& "$env:LOCALAPPDATA\UOSA\start-uosa-agent.cmd"
```

If you used a custom `InstallDir`, replace `%LOCALAPPDATA%\UOSA` with that path.

Check health:

```powershell
curl.exe http://127.0.0.1:9000/health
curl.exe http://127.0.0.1:8443/health
```

## 5. Submit the first job

Replace the key and model name:

```powershell
$headers = @{ Authorization = "Bearer replace-with-a-long-random-secret" }
$body = @{ model = "llama3.2"; prompt = "Hello"; max_tokens = 32 } | ConvertTo-Json
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:9000/v1/jobs" -Headers $headers -ContentType "application/json" -Body $body
```

You can check the saved `job_id`:

```powershell
Invoke-RestMethod -Uri "http://127.0.0.1:9000/v1/jobs/JOB_ID" -Headers $headers
```

## 6. Start automatically at sign-in

In Windows Task Scheduler, create two `At log on` tasks:

- `UOSA Hub`: program `cmd.exe`, arguments `/c` and the path to `start-uosa-hub.cmd`;
- `UOSA Agent`: program `cmd.exe`, arguments `/c` and the path to `start-uosa-agent.cmd`.

If the tasks run as another user, make sure that user can read the `.cmd`, state and outbox files.

## 7. Check the Windows build

On a development machine with Go and Python:

```powershell
py test_windows_support.py
```

The script checks that the installer and guide exist and builds Windows amd64 and arm64 `.exe` files for both components. This is a cross-build check, not proof of real GPU inference.

You can also test the installer on a machine with PowerShell:

```powershell
$env:PATH = "C:\Go\bin;$env:PATH"
.\install-windows.ps1 -InstallDir ".\uosa-windows-test"
```

Expected result: both `.exe` files and both `.cmd` launchers are created. Use `Test-Path` to verify each file.

## Common errors

| Error | Solution |
|---|---|
| `go: The term 'go' is not recognized` | Install Go and restart PowerShell. |
| `Execution of scripts is disabled` | Start with `-ExecutionPolicy Bypass` or change the ExecutionPolicy. |
| `401 unauthorized` | Compare the API key in both `.cmd` files. |
| `no online node available` | Start Agent and the Ollama-compatible engine, then check heartbeat. |
| Port already in use | Stop the previous process or change `UOSA_HUB_PORT`/`UOSA_AGENT_PORT`. |
| Windows Firewall | Allow incoming connections on the Hub and Agent ports for your local network. |

Additional general instructions: [beginner guide](./beginner-guide.md).
