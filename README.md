# RehApp

RehApp is a mobile-first Flutter web app for the KI Support programme, with Swedish and English content.

## Repository layout

- The repository root contains the Flutter frontend. Run `flutter build web` from the root and deploy `build/web/` to a static web host.
- [`pocketbase/`](pocketbase/) contains the backend Go module, which embeds [PocketBase as a Go package](https://pocketbase.io/docs/go-overview/). Build the API with `go build` from that directory and deploy it separately with persistent storage for `pb_data/`.

Before building the frontend for deployment, set `pocketBaseUrl` in [lib/main.dart](lib/main.dart) to the deployed PocketBase HTTPS URL.

## Run locally

Install Flutter with Dart 3.10.7 or later in the 3.x series, and use Chrome or Edge. Run this command from the repository root.

```powershell
flutter pub get
```

If the checkout is missing `web/`, generate it once with `flutter create . --platforms web`.

Sign-in and progress require a running PocketBase API. Use Go 1.27 or later and run these commands from the repository root.

```powershell
cd pocketbase
go run . serve
```

On first launch, follow PocketBase's installer link to create a superuser. In the [PocketBase dashboard](http://127.0.0.1:8090/_/), create a development account in the `users` auth collection. For progress tracking, create a `modules` collection with a `user_id` relation to `users` and a JSON `content` field. Set its API rules so each user can only read and write their own progress. If you already have a PocketBase instance, set `pocketBaseUrl` in [lib/main.dart](lib/main.dart) to its URL.

Launch the app from a second terminal at the repository root, then sign in with the development account.

```powershell
flutter run -d chrome
```

Use `flutter run -d edge` for Edge. You can also open [VisualDesign.html](VisualDesign.html) directly in a browser to preview the design.

## Useful commands

- `flutter analyze` checks the Dart code.
- `flutter test` runs the widget test without PocketBase.
- `flutter build web` writes the release build to `build/web/`.
