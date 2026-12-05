export type Community = {
  id: string;
  name: string;
  slug: string;
  description: string;
  rules: string;
  status: string;
  joined: boolean;
  member_count: number;
};
export type Post = {
  id: string;
  community_id: string;
  community_name: string;
  author_id: string;
  author_name: string;
  title: string;
  body: string;
  created_at: string;
  updated_at: string | null;
  is_owner: boolean;
  reacted: boolean;
  reaction_count: number;
  comment_count: number;
};
export type Comment = {
  id: string;
  parent_id: string | null;
  parent_preview: { author_name: string; body: string } | null;
  author_id: string | null;
  author_name: string;
  body: string;
  status: string;
  is_owner: boolean;
  created_at: string;
  updated_at: string | null;
};
