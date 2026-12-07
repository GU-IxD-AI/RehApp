# RehApp

RehApp is a mobile-first Flutter web app for the KI Support programme, with Swedish and English content.

## Run locally

Install Flutter with Dart 3.10.7 or later in the 3.x series, and use Chrome or Edge. Run this command from the repository root.

```powershell
flutter pub get
```

If the checkout is missing `web/`, generate it once with `flutter create . --platforms web`.

For sign-in and progress, start [PocketBase](https://pocketbase.io/docs/) from the directory containing its Windows executable.

```powershell
.\pocketbase.exe serve --http=127.0.0.1:8291
```

In the [PocketBase dashboard](http://127.0.0.1:8291/_/), create a development account in the `users` auth collection. For progress tracking, create a `modules` collection with a `user_id` relation to `users` and a JSON `content` field. Set its API rules so each user can only read and write their own progress. If you already have a PocketBase instance, set `pocketBaseUrl` in [lib/main.dart](lib/main.dart) to its URL.

Launch the app from a second terminal at the repository root, then sign in with the development account.

```powershell
flutter run -d chrome
```

Use `flutter run -d edge` for Edge. You can also open [VisualDesign.html](VisualDesign.html) directly in a browser to preview the design.

## Useful commands

- `flutter analyze` checks the Dart code.
- `flutter test` runs the widget test without PocketBase.
- `flutter build web` writes the release build to `build/web/`.
