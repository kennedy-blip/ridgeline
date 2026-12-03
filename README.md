# RIDGELINE: OPEN GRAVITY

Game-first off-road riding sandbox using Vue 3.5, Three.js and pure ES2024 JavaScript.

## Run
```bash
npm install
npm run dev
npm run build
```

## Android
Install JDK 17 and Android Studio, then run `npx cap add android`, `npm run build`, `npx cap sync android`, and open the Android project. The tagged GitHub Actions workflow builds an APK and attaches it to a GitHub Release. No fake or placeholder APK is included.

## Controls
WASD / arrows ride, F mount, E garage, C camera, Space hop. On mobile use touch controls; motion steering is capability-gated.

Frame rate and sensor sampling depend on the device and browser. Rust is a reference physics module; the production browser simulation uses the synchronized JavaScript implementation. Go API validates requests but does not claim durable leaderboard storage until a database is configured.