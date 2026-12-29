export type DatingSettings = {
  bio: string;
  prompt: string;
  gender: string;
  interested_in: string[];
  min_age: number;
  max_age: number;
  intention: string;
  discoverable: boolean;
  show_communities: boolean;
};
export type DatingProfile = {
  pending_like?: boolean;
  id: string;
  display_name: string;
  age: number;
  bio: string;
  prompt: string;
  intention: string;
  interests: string[];
  shared_interests: string[];
  shared_communities: string[];
  photos: string[];
};
export type LikeProfile = {
  id: string;
  display_name: string;
  age: number;
  photo_id: string | null;
  conversation_id: string | null;
};
export type Match = {
  mutual: boolean;
  phase: "new" | "waiting" | "reply" | "open" | "ended";
  id: string;
  user_id: string;
  display_name: string;
  status: string;
  created_at: string;
  unread?: number;
  last_message?: string | null;
};
