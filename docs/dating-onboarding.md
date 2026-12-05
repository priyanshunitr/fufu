# Dating setup during onboarding

6 December 2026.

Signup now has two profile steps after authentication:

1. First name, birthday, and acceptance of community rules. The existing server-side 18+ check remains authoritative.
2. At least one uploaded photo, a bio of at least 10 characters, gender, who to meet, age preferences, and relationship intention. New users explicitly select who they want to meet; the initial age range is 18–30 and intention is “figuring it out.” Optional prompts and shared-community visibility remain in settings.

“Start swiping” saves the dating profile with discovery enabled, waits for a successful response, then opens Discover. The screen explains profile visibility before submission. Uploads must finish and the photo list must reload successfully before submission is available. Validation and request failures keep the user in setup with an error. The backend still checks the photo and bio inside the same transaction that enables discovery.

Entering the main tabs loads the saved dating profile and photo list. Incomplete accounts, including accounts created with the previous APK, return to setup with existing photos and saved preferences. Failed requests show a retry screen instead of being treated as an incomplete profile. A complete profile whose discovery was deliberately paused passes this check without being re-enabled. Completing setup makes swiping available; the number of cards still depends on reciprocal preferences and previous swipes.

The shared photo editor and dating form also serve the existing photo/settings screens. No database migration or changes to existing users' preferences are required.

Validation: frontend typecheck, lint, six Node tests for profile readiness and validation, and the Android production JavaScript export targeting the Render API pass. The previously delivered APK contains the old flow and must be rebuilt to include this change. Device testing remains with the owner.
