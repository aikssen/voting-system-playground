export type AuthUser = {
  id: string;
  name: string;
  email: string;
  created_at: number;
};

export type AuthResponse = {
  token: string;
  user: AuthUser;
};

export type FeatureAuthor = {
  id: string;
  name: string;
};

export type FeatureItem = {
  id: string;
  title: string;
  description: string;
  author: FeatureAuthor;
  created_at: number;
  vote_count: number;
  has_voted: boolean;
};

export type FeaturePage = {
  items: FeatureItem[];
  page: number;
  limit: number;
  total: number;
  has_more: boolean;
};

export type VoteResponse = {
  feature_request_id: string;
  vote_count: number;
  has_voted: boolean;
};

export type SortMode = 'newest' | 'most_voted' | 'trending';
