# YouTube Music App - No API Key Required 🎵

A mobile music app that searches and plays music from YouTube **without requiring an API key**.

[![Build APK](https://github.com/YOUR_USERNAME/youtube-music-app/actions/workflows/android-build.yml/badge.svg)](https://github.com/YOUR_USERNAME/youtube-music-app/actions)

## 📥 Download

Get the latest APK from the [Releases page](https://github.com/YOUR_USERNAME/youtube-music-app/releases) or [Actions tab](https://github.com/YOUR_USERNAME/youtube-music-app/actions).

## ✨ Features

- 🔍 **Search YouTube** - No API key needed!
- 📋 **Real Results** - Live search from YouTube
- ▶️ **Play on YouTube** - Opens in YouTube app
- 🔄 **Pull to Refresh** - Easy to refresh results
- 🎨 **Material Design** - Clean, modern UI
- 🆓 **100% Free** - No quotas, no limits

## 🏗️ Build It Yourself

### Prerequisites
- JDK 17 or higher
- Android SDK (API 34)
- Gradle 8.0+

### Build Commands
```bash
cd android
chmod +x gradlew
./gradlew assembleDebug
```

The APK will be at: `android/app/build/outputs/apk/debug/app-debug.apk`

## 📱 Installation

1. Download the APK
2. Enable "Install from Unknown Sources" in Android settings
3. Install the APK
4. Open "YouTube Music" app
5. Search and enjoy!

## 🔧 How It Works

Instead of using the official YouTube Data API (which requires an API key and has quotas), this app:
1. Makes direct HTTP requests to YouTube's public search pages
2. Parses the HTML to extract video information
3. Displays real search results
4. Opens videos in the official YouTube app

## ⚠️ Disclaimer

This app is for personal use only. Respect YouTube's Terms of Service. All videos are played in the official YouTube app.

## 📄 License

Free for personal use.

## 🙏 Credits

Built with:
- Android (Java)
- OkHttp for HTTP requests
- Gson for JSON parsing
- Material Design Components