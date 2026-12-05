# Material UI refresh

6 December 2026.

The app now uses a shared light Material 3 visual system built with the existing React Native components. A rose primary color keeps the brand recognizable; tonal surfaces, restrained type weights and consistent spacing replace the full-screen gradients, rainbow tiles and heavy decoration.

The work is separated into three commits: shared color roles and controls; onboarding and form layouts; main screens and navigation. No database migration or dependency change is required.

- Shared controls: filled, outlined, tonal and text button variants; outlined fields with focus feedback; compact selection chips with checked states; 48-point touch targets on shared buttons and icon controls.
- Onboarding: step progress, photo grid, inline age fields, compact gender and preference choices. The existing validation and automatic discovery enablement are preserved.
- Navigation: 64-point app bars, titled screens and an 80-point bottom bar with a tonal selected indicator, plus safe-area spacing.
- Main screens: consistent community tiles, quieter swipe controls, simpler empty and match states, clearer chat and feed typography, and a reduced profile header. The photo scrim remains for text readability.

## Verification

Typecheck, lint, six onboarding validation tests and the Android production JavaScript export targeting the Render API pass. The primary button text contrast is 6.52:1; body text, supporting text and selected-chip text pairings also exceed 4.5:1 in the light theme.

The actual React Native web build was visually inspected in the in-app browser using an isolated local fixture API. Checked sign-in, onboarding, populated/empty Discover, Explore, feed, Chats and Profile. Completing the form successfully opened Discover. A narrow viewport check found no horizontal document overflow. Preview photos and accounts were synthetic; no live account preferences were changed. The final feed and conversation styles also pass the production Android bundle check.

This is not a native Material component-library migration. Dark mode and native device QA are not part of this pass. The previously delivered APK is unchanged and must be rebuilt to include these UI changes.

References: [Android color roles and contrast](https://developer.android.com/design/ui/mobile/guides/styles/color), [React Native press feedback and touch areas](https://reactnative.dev/docs/pressable).
