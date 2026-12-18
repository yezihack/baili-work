# Music Module and DLNA Casting

The **Music module** is embedded within the workbench, connecting directly from the Go backend to the **Music Catalog Service** for music discovery and playback. On the left navigation it appears as the "Music" group page, and on the Dashboard as the "Now Playing Card". It is part of the workbench — not a standalone app and not a replacement for the workbench. The persistent bottom **Player Bar** keeps music with you while you code, read news or take Notes.

::: tip Scan to Log In for the Full Catalog and Personal Playlists
Go to the music account section in **System Management → Basic Settings** and scan the QR code to log in to your NetEase Cloud Music account. After login, the **Music Credential** is stored encrypted with AES-GCM in the local **Workbench DB** `secrets` table (strictly isolated from AI Keys) and is never written to disk in plain text.
:::

---

## 1. Discover Music

"Music → Discover" aggregates **popular recommended Playlists, daily recommended Tracks, personalized recommendations and mainstream charts** in one place, ideal for quickly picking background music when you open the workbench.

![Music module Discover page: popular recommendations, personalized recommendations and charts](/images/en/music-discover.webp)
*Discover page: popular Playlists, daily recommendations, personalized recommendations and charts in one view; click a Playlist to see details or play the whole list*

- Clicking a Playlist or chart card opens its detail page with the full Track list, or you can click the card's play button "Play All" to fill the local **Play Queue**;
- Daily recommended Tracks support playing all with one click, or clicking a single Track to insert it into the current Play Queue and start listening immediately.

---

## 2. Immersive Player Page and Word Lyrics

"Music → Player" is the immersive main stage for the current Track: the left shows the high-resolution album cover (automatically extracting the cover's dominant color to render a soft ambient glow) and the core control area, while the right scrolls **Word Lyrics** with a timeline in sync.

![Music player page: cover-derived ambient glow, playback controls and Word Lyrics](/images/en/music-player.webp)
*Music player page: the current Track's cover, mode switching, progress controls and Play Queue drawer on the left, with word-level highlighted lyrics on a timeline on the right*

- **Four local play modes**: One-click switching among **Sequential → Loop → Shuffle → Single Track Loop** (persisted locally, does not modify queue contents and does not sync with your account);
- **Local Play Queue and Playback Resume**:
  - Click the queue button to expand the local **Play Queue** drawer to view or adjust the upcoming order (affects only the local queue, never rewrites the cloud Playlist);
  - On app exit, the current Play Queue, Track and playback progress are automatically recorded; on next launch the queue is restored and playback resumes.
- **Persistent bottom Player Bar**: When you switch to any other page in the workbench, the bottom **Player Bar** always provides play/pause, progress dragging, volume, heart liked, play mode, queue and casting controls; click the headphone icon on the right of the Status Bar to **hide the Player Bar with one click (only hides the interface, audio playback continues uninterrupted)**.

---

## 3. Music Search

"Music → Search" searches **Tracks, Playlists and artists** in one go by keyword, with quick entry points for popular searches.

![Music Search page: categorized results for Tracks, Playlists and artists](/images/en/music-search.webp)
*Music Search page: enter a keyword and press Enter to show results in three categories — Tracks, Playlists and artists — with click-to-play and one-click hearting*

- Clicking any **Track** in the results inserts it **after the current Track** and starts playing immediately; when it finishes, playback continues naturally along the subsequent Play Queue.

---

## 4. Playlist Management

"Music → Playlists" browses the **"Created by Me"** and **"Favorited by Me"** **Playlists** in the logged-in account's cloud.

![Music Playlists page: cover grid of created and favorited Playlists](/images/en/music-playlists.webp)
*Music Playlists page: switch between "Created by Me / Favorited by Me" at the top, click a cover to open the Playlist detail and "Play All" with one click*

- In a Playlist detail, "Play All" loads the whole Playlist into the local Play Queue in cloud order;
- Dragging to reorder the local Play Queue is saved only on this machine and never alters the original cloud Playlist order.

---

## 5. Liked Music

"Music → Liked Music" gathers every Track you have hearted.

![Liked Music: local liked Track snapshot list](/images/en/music-liked.webp)
*Liked Music: hearted Tracks are persisted as snapshots in the local Workbench DB, viewable offline and best-effort synced to the cloud after login*

- Clicking a Track's heart first writes a local **Workbench DB** snapshot (title, artist, album, cover and duration), then makes a best-effort sync to the cloud catalog account;
- Even offline or with an expired Music Credential, this page still shows your full liked list.

---

## 6. LAN DLNA Casting (Xiaomi Speaker, etc.)

The workbench has a built-in UPnP/DLNA control point and local audio stream forwarding service, so you can cast the playing Track directly to a DLNA renderer on the same LAN (such as a Xiaomi Speaker Pro, Sonos or a smart TV):

1. Make sure your computer and the speaker are on the **same LAN / Wi-Fi**, and enable the speaker's DLNA casting switch;
2. Click the **cast icon** on the bottom **Player Bar**; the workbench automatically searches for available DLNA devices on the LAN;
3. After selecting a target speaker and starting the cast, the computer mutes automatically and becomes a remote — you can directly control the speaker's **play / pause / next track / seek / volume** from the Player Bar (built-in volume debouncing avoids high-frequency requests);
4. Click "Disconnect Casting" at any time to switch back to the local speaker.
