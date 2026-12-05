import type { DatingSettings } from "./types";

const genders = ["man", "woman", "nonbinary"];
const intentions = ["relationship", "casual", "figuring_it_out"];

export function datingValidationError(
  profile: DatingSettings,
  requireBio = profile.discoverable,
): string {
  if (requireBio && Array.from(profile.bio.trim()).length < 10)
    return "Write a short bio of at least 10 characters.";
  if (Array.from(profile.bio.trim()).length > 500)
    return "Keep your bio within 500 characters.";
  if (!genders.includes(profile.gender)) return "Select your gender.";
  if (
    !profile.interested_in.length ||
    new Set(profile.interested_in).size !== profile.interested_in.length ||
    profile.interested_in.some((value) => !genders.includes(value))
  )
    return "Choose who you would like to meet.";
  if (
    !Number.isInteger(profile.min_age) ||
    !Number.isInteger(profile.max_age) ||
    profile.min_age < 18 ||
    profile.max_age > 120 ||
    profile.min_age > profile.max_age
  )
    return "Choose an age range from 18 to 120, with the maximum at least the minimum.";
  if (!intentions.includes(profile.intention)) return "Choose what you are looking for.";
  return "";
}

export function isDatingProfileComplete(
  profile: DatingSettings | null,
  photoCount: number,
): boolean {
  // Completion and visibility are separate: a complete, paused profile stays paused.
  return !!profile && photoCount > 0 && !datingValidationError(profile, true);
}
