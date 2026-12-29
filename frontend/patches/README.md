# Private photo cache

`@d11/react-native-fast-image` is patched to keep authenticated photos in memory,
never in its persistent image cache. The patch is applied by `npm ci`/`npm install`.

- Android disables Glide disk caching. Prefetch and display use the same bounded
  720×960 decode request without a Glide transformation, so the next ten images
  can be reused from memory. The native ImageView still applies cover/contain.
- iOS queries and stores only memory images. Prefetch uses per-request auth
  headers rather than a shared global Authorization header.
- Discovery URLs are scoped to a visit; sign-out clears the memory cache.

Review these guarantees when upgrading FastImage. Do not remove the patch merely
to resolve an install conflict. iOS native changes require verification on macOS.

## Android Gradle compatibility

The Android Gradle patches use explicit Groovy property assignments in
native dependencies' build scripts. The values stay the same.
When updating these libraries, check which fixes are included upstream and
run the Android build with `--warning-mode=fail` to catch new Gradle deprecations.
