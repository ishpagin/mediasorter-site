# Mediasorter

> Mediasorter is a free, open-source desktop app for Windows, macOS (Apple Silicon) and Linux that sorts a home photo and video archive from local folders, a NAS or Google Drive: it groups photos by people (face recognition), sorts them into 32 scene categories, finds shots by a text description, and stacks series and duplicates. The AI models run on the user's computer; photos are not sent to the developer or any third party.

## What it does

- Finds faces and groups them by person. Name a person once and all their photos show up on one page.
- Sorts photos into 32 scenes (sea, mountains, food, cats, kids, documents, receipts, screenshots and more), no manual tagging.
- Text search, in English or Russian: "cake with candles", "passport", "cat on the sofa".
- Stacks series and duplicates, including copies resent through Telegram or WhatsApp, and keeps the best shot with one button.
- Collections: pick photos, pack them into a ZIP and send; or make one collection per person in one click.
- Ctrl+Z / Cmd+Z undoes any action. Deleted files go to a `_photosorter_deleted` quarantine folder next to the archive until the user deletes it. Originals are not modified.
- Formats: JPEG, HEIC, PNG, WebP, RAW (CR3, CR2, NEF, ARW, DNG), MP4, MOV, MKV, AVI. Faces in videos are found frame by frame.

The app interface is in Russian for now.

## Privacy

Faces, scenes and text search are computed on the user's computer. Photos are never sent to the developer or to any third-party server: there is no account system, no telemetry and no developer-run server. Photo sources can be local folders, a NAS or Google Drive. For Google Drive the user signs in with Google inside the app and grants it read-only access to their Drive. The app downloads photos from the user's own Drive to the computer for analysis, deletes them after analysis, and caches opened originals up to a size limit the user sets. The internet is needed once to download the AI models (about 2 GB) and whenever Google Drive is read; local folders need no internet after that. Names and collections are stored in a local database: `%LOCALAPPDATA%\Mediasorter` on Windows, `~/Library/Caches/Mediasorter` on macOS, `~/.cache/mediasorter` on Linux.

## Platforms and requirements

- Windows 10 (version 1903 or newer) or Windows 11, 64-bit. Any DirectX 12 GPU is used if present.
- macOS 11 Big Sur or newer, Apple M1 or newer only. No Intel Mac build.
- Linux x64 with glibc 2.34 and WebKitGTK 4.1 (Ubuntu 22.04, Debian 12, Fedora 36 or newer). NVIDIA GPU with driver 525+ is used if present (CUDA, 1.5 GB, downloaded once).
- A GPU is optional; on CPU the first scan takes longer.
- Memory: runs with 8 GB, full speed with 16 GB. The models take 5-6 GB during the first scan.
- Disk: 5 GB free (8 GB with NVIDIA on Linux).
- Speed: about 20,000 photos in 2-2.5 hours on a Mac with M3 Max, overnight on a regular laptop. After the first scan only new files are processed.
- Server mode: runs as a Docker server on a NAS or any x64 home computer, opened in a browser or from the desktop app.

## Pricing and license

Free for personal use under the PolyForm Noncommercial 1.0.0 license. Using, changing and sharing it is allowed as long as no money is made with it. Selling the app or running a paid service on it is not allowed. For commercial use, contact the author.

## Links

- [Download the latest release](https://github.com/ishpagin/mediasorter/releases/latest)
- [Source code](https://github.com/ishpagin/mediasorter)
- [Russian page](https://mediasorter.shpagin.dev/ru/)
- [Full page as markdown](https://mediasorter.shpagin.dev/index.md)
- [FAQ](https://mediasorter.shpagin.dev/#faq)
