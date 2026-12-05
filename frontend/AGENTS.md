# Frontend development

This is plain React Native 0.88 with React Navigation. Do not reintroduce Expo.
The Android project is owned source in android/; edit it directly, never regenerate it.
Use npm install and commit package-lock.json. Preserve the Android application ID and release signing key.
Run npm run lint, npm run typecheck, npm test, and npm run build:web after relevant changes.
For native dependency changes, verify an Android Gradle build. Android Studio debug embeds JavaScript;
metroDebug is the optional Fast Refresh variant. Keep native compilation limits for Windows.
Never commit .local/, signing credentials, backend secrets, or local.properties.
