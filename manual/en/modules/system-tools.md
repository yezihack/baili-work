# System Tools and Traffic Monitoring

The **System Tools** group targets development and debugging, network troubleshooting and hardware resource monitoring, providing four native collection tools: **process resources and hardware specs, GPU monitoring, port viewing and traffic monitoring**. All sampling is done by Go calling native operating-system interfaces, following strict tab-polling discipline — polling in the front end pauses immediately when you leave a page, so no CPU is wasted in the background.

---

## 1. Process Resources and Local Hardware Specs

"System Tools → Process Resources" breaks free of the traditional Task Manager's flat list of scattered PIDs by automatically **aggregating multi-process applications by software name** for CPU, **Working Set** memory and dedicated GPU memory usage, so you can see at a glance "which piece of software is eating the resources".

![System Tools process resources: software-aggregated usage, global share pie chart, AI Chinese software names and hardware specs](/images/en/system-processes.webp)
*Process Resources page: whole-machine summary and local hardware spec panel at the top, global CPU/memory/GPU-memory share pie charts, and a resource detail table aggregated by software*

### Core Capabilities

- **Local static hardware spec panel**: On page mount, reads and caches once the local CPU model and core topology, memory module generation/frequency/slot details (DDR4/DDR5), graphics card information and motherboard BIOS specs.
- **AI Chinese software-name annotation**: Ships with a Chinese/English dictionary of common system and development software; unfamiliar executable names can be auto-annotated with Chinese descriptions via AI once AI integration is enabled and cached locally at `~/.bailiwork/process-names.zh.json`.
- **Three-tier resource perspective**:
  1. Top whole-machine summary card (total processes / software count / CPU / Working Set memory / dedicated GPU memory);
  2. A global share pie chart intuitively showing the biggest resource consumers;
  3. Click any software row to open a detail drawer showing that software's share of the whole machine, per-child-process PID details and hourly live monitoring lines.
- **Safely end a process tree**: Click "End" and confirm a second time; Go re-enumerates all same-named PIDs and the child process tree in real time and terminates them safely. Critical system processes (such as `explorer.exe`, `dwm.exe`, `System`) and the workbench's own processes are protected by a backend whitelist and refused termination.

---

## 2. GPU Monitoring

"System Tools → GPU Monitoring" collects in real time GPU engine utilization, dedicated and shared GPU memory usage, GPU temperature, power draw and fan-speed curves, and lists all processes using GPU memory (ideal for monitoring memory headroom when running local LLM inference, video rendering or graphics debugging).

![System Tools GPU monitoring: utilization/memory/temperature/power curves and GPU process list](/images/en/system-gpu.webp)
*GPU Monitoring page: live scrolling curves of GPU utilization, GPU memory, temperature and power draw, with per-process GPU memory and compute usage listed below*

- **Pause and filtering**: Pause curve scrolling with one click to freeze and observe peaks; the process list below supports keyword filtering and a "Active GPU Processes Only" toggle;
- **Per-process GPU monitoring drawer**: Click the "Monitor" button on any process row to start a Go-side background sampling session that continuously records that process's GPU / GPU memory / CPU / memory history curves (uninterrupted even when you switch tabs, with customizable sampling interval and time window);
- **Process protection**: Ordinary processes that are hung or abnormally hogging GPU memory can be terminated; critical system processes and the workbench itself are likewise backend-protected.

---

## 3. Port Viewing

"System Tools → Ports" scans in real time all **TCP and UDP ports** in the listening state (`LISTEN`) on the local machine, helping developers instantly locate the process occupying a port when facing `address already in use` or investigating the LAN exposure surface.

![System Tools port viewing: listening TCP/UDP ports, exposure-scope filter and process paths](/images/en/system-ports.webp)
*Ports page: shows the listening protocol, local address and port, exposure-scope tag, PID, process name and full executable path*

- **Three instant local filters**:
  - **Protocol filter**: All / `TCP` / `UDP`;
  - **Exposure-scope filter**: `Externally Exposed` (such as `0.0.0.0` / `::`, flagged in prominent red as a security risk) / `Local Only` (`127.0.0.1` / `::1`) / `Specific NIC`;
  - **Keyword search**: Matches port number, PID, listening address, process name and executable path simultaneously.
- Every click of "Refresh" re-collects in real time on the Go side; no stale cache is returned.

---

## 4. Traffic Monitoring

"System Tools → Traffic" uses Windows-native `iphlpapi.dll` (`GetIfTable2Ex` 64-bit byte counters and `GetExtendedTcpTable`) to monitor in real time the machine-wide and per-NIC upstream/downstream throughput and active TCP networking processes, sharing the same underlying sampling source as the bottom Status Bar's real-time traffic and the Windows taskbar bandwidth progress bar (the waveform keeps filling from a background ring buffer after you leave the page, and resumes seamlessly when you return).

![System Tools traffic monitoring: live download/upload waveforms, NIC traffic details and active TCP connections](/images/en/system-traffic.webp)
*Traffic page: monitoring scope and time-window switches at the top, four rate/cumulative/bandwidth KPI cards, live upstream/downstream waveform charts, plus NIC traffic details and a process-aggregated active TCP connection table*

### Core Capabilities

- **Automatic physical-NIC deduplication and scope switching**: By default aggregates "active physical NICs (auto-deduplicated)", automatically excluding virtual NICs, VPN and loopback interfaces to prevent double-counting; you can also switch to "all active NICs combined (including virtual/VPN)" in the top drop-down, or click **"Monitor Individually"** on any NIC in the detail table to focus a single interface.
- **Four-dimension KPIs and multi-window live waveforms**:
  - The four top KPI cards show in real time download rate (with peak and window average), upload rate (with peak and window average), cumulative up/down for this session and error/dropped-packet counts, plus current bandwidth utilization and `ESTABLISHED` connection count;
  - The live waveform supports **60 seconds / 5 minutes / 15 minutes** window switching, with independent download/upload curve toggles, one-click "Pause" to freeze and observe, or "Reset Totals" to clear this session's statistics.
- **NIC details and active TCP connections dual views**:
  - **NIC traffic details**: Lists each NIC's type (physical / virtual / loopback), connection status, IP address, negotiated speed, live download/upload rates, session total and since-boot total traffic, with virtual and loopback NICs collapsed by default (toggle to view);
  - **Active TCP connections**: Supports "Aggregate by Process" (summarizing each process's PID, `ESTABLISHED` / `TIME_WAIT` / `CLOSE_WAIT` counts and main remote targets) and "Per-Connection Details" views, with an "Established Only" filter and quick search by process, IP, port or status.
- **Status Bar and taskbar linkage**: Clicking the live network-speed reading in the bottom Status Bar goes straight to this page; you can also set the Windows taskbar progress bar to "Real-time Traffic" in "System Management → Basic Settings → Modules & Interface" and specify a reference bandwidth (such as 100M / 300M / 500M / 1000M / 2.5G or automatic by NIC negotiated speed).
