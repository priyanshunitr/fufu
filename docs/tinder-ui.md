# Tinder-style mobile interface verification

Historical pre-migration QA. The current app uses plain React Native; see [Android setup](android-release.md).

Date: 5 December 2026. Runtime: Expo SDK 58 / React Native 0.88, Pixel_8a Android 14 emulator, local Go API and PostgreSQL.

## Implemented

- Discover is the first tab. Large private-photo cards support horizontal like/pass gestures, tap targets for previous/next photos, interest chips, full-profile navigation, and circular actions.
- Existing passes can be reconsidered. A mutual like opens a match dialog with a direct link to the conversation.
- Explore contains the community directory and joined-community feed. Compact reaction/reply controls retain the existing APIs; post management and reporting are in the options menu.
- Chats has match avatars, search, unread counts and real last-message previews. Conversations use message bubbles, read status, a keyboard-aware composer, and a safety menu.
- Profile has an avatar, photo/edit shortcuts and settings rows. Shared screens use compact headers, white surfaces, coral/pink primary controls, and pill buttons.
- The app retains fufu branding and existing behavior. This is a recreation of Tinder's familiar visual language, not feature parity with Tinder subscriptions, Boost, Super Like or every current Tinder screen. Info and safety actions occupy those two circular action positions.

## Native checks

- Alex: discovery photo loads with authenticated expo-image; swipe-left removes Maya; reconsider restores her.
- Jamie: like/pass buttons advance candidates; swipe-right on Maya creates a real mutual match; the match dialog opens the correct new chat. The new test account was hidden from discovery afterward.
- Alex/Sam: a message sent from the new composer persists. The input and send button remain above the Android keyboard. Existing read markers and history render correctly.
- Explore directory, joined feed, profile, sign-out, and returning-account navigation exercised. A generated fictional adult portrait is local QA data only, not a bundled or public member profile.
- Local screenshots and test tokens are ignored under backend/.local. Tokens are not recorded in this document.

## Checks and limits

Frontend lint and typecheck passed. Android/iOS/web export passed. Go/PostgreSQL tests and go vet passed, including last-message privacy assertions. Android UI checks complement the earlier full member-flow run in android-qa.md; iOS, physical devices, payment features and production providers were not exercised.

See ../design-qa.md for visual comparison and intentional adaptations.
